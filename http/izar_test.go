// Copyright © 2026 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	client "github.com/attestantio/go-eth2-client"
	"github.com/attestantio/go-eth2-client/api"
	eth2http "github.com/attestantio/go-eth2-client/http"
	"github.com/attestantio/go-eth2-client/spec/izar"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// izarRequest is a request the Izar test server saw.
type izarRequest struct {
	method  string
	path    string
	body    string
	version string
}

// izarTestServer serves the orb-devnet-1 captures in testdata/izar (Silver) and records the requests to Izar routes.
func izarTestServer(t *testing.T) (client.Service, func() []izarRequest) {
	t.Helper()

	return izarCaptureServer(t, "izar", "Silver/v0.1.0-alpha.27", "80", map[string]string{
		"/eth/v1/config/spec":                   "spec.json",
		"/eth/v1/beacon/genesis":                "genesis.json",
		"/eth/v1/config/fork_schedule":          "fork_schedule.json",
		"/eth/v1/beacon/states/head/validators": "validators_by_xmss40.json",
		"/eth/v1/validator/duties/attester/2":   "attester_duties_e2.json",
		"/eth/v2/validator/duties/proposer/2":   "proposer_duties_v2_e2.json",
		"/eth/v1/validator/duties/ptc/2":        "ptc_duties_e2.json",
		"/eth/v2/beacon/pool/attestations":      "",
	})
}

// izarCaptureServer serves the captures in testdata/<dir> at the routes, as the beacon node of the version string
// with the head slot, and records the POST requests.
func izarCaptureServer(t *testing.T, dir, nodeVersion, headSlot string, routes map[string]string) (client.Service, func() []izarRequest) {
	t.Helper()

	var (
		mu       sync.Mutex
		requests []izarRequest
	)

	file := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join("testdata", dir, name))
		require.NoError(t, err)

		return data
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/eth/v1/node/syncing":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"head_slot":"` + headSlot + `","sync_distance":"0","is_optimistic":false,"is_syncing":false}}`))

			return
		case "/eth/v1/node/version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"version":"` + nodeVersion + `"}}`))

			return
		}

		name, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)

			return
		}

		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)

			mu.Lock()
			requests = append(requests, izarRequest{
				method:  r.Method,
				path:    r.URL.Path,
				body:    string(body),
				version: r.Header.Get("Eth-Consensus-Version"),
			})
			mu.Unlock()
		}

		if name == "" {
			w.WriteHeader(http.StatusOK)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(file(name))
	}))
	t.Cleanup(server.Close)

	service, err := eth2http.New(t.Context(),
		eth2http.WithAddress(server.URL),
		eth2http.WithAllowDelayedStart(true),
		eth2http.WithLogLevel(zerolog.Disabled),
	)
	require.NoError(t, err)

	return service, func() []izarRequest {
		mu.Lock()
		defer mu.Unlock()

		return append([]izarRequest(nil), requests...)
	}
}

func testXMSSKey(t *testing.T, hexKey string) izar.XMSSPubKey {
	t.Helper()

	var key izar.XMSSPubKey
	require.NoError(t, key.UnmarshalJSON([]byte(`"`+hexKey+`"`)))

	return key
}

// TestIzarValidators looks validators up by their 40-byte keys; the beacon node answers with 48-byte padded keys,
// which decode to the same keys the duties carry.
func TestIzarValidators(t *testing.T) {
	service, requests := izarTestServer(t)

	key := testXMSSKey(t, "0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136")

	res, err := service.(client.IzarValidatorsProvider).IzarValidators(t.Context(), &api.IzarValidatorsOpts{
		State:   "head",
		PubKeys: []izar.XMSSPubKey{key},
		Indices: []phase0.ValidatorIndex{1},
	})
	require.NoError(t, err)
	// The capture answers the key's validator only.
	require.Len(t, res.Data, 1)
	require.Equal(t, key, res.Data[0].Validator.PublicKey)
	require.Equal(t, uint64(8192000000000), uint64(res.Data[0].Balance))

	got := requests()
	require.Len(t, got, 1)
	require.JSONEq(t, `{"ids":["1","0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136"]}`, got[0].body)

	_, err = service.(client.IzarValidatorsProvider).IzarValidators(t.Context(), &api.IzarValidatorsOpts{State: "head"})
	require.ErrorIs(t, err, client.ErrInvalidOptions)
}

func TestIzarAttesterDuties(t *testing.T) {
	service, requests := izarTestServer(t)

	res, err := service.(client.IzarAttesterDutiesProvider).IzarAttesterDuties(t.Context(), &api.AttesterDutiesOpts{
		Epoch:   2,
		Indices: []phase0.ValidatorIndex{0, 1, 2, 3},
	})
	require.NoError(t, err)
	require.Len(t, res.Data, 4)
	require.Equal(t, "0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136", res.Data[0].PubKey.String())
	require.Equal(t, "0x9ea4a337479a91992a58193c78c5266b6f9bdda3fc37c759ece095ccbb15da91", fmt.Sprintf("%#x", res.Metadata["dependent_root"]))

	got := requests()
	require.Len(t, got, 1)
	require.JSONEq(t, `["0","1","2","3"]`, got[0].body)

	// The duties are for epoch 2: asking for epoch 3 at that route would be refused as out of range.
	_, err = service.(client.IzarAttesterDutiesProvider).IzarAttesterDuties(t.Context(), &api.AttesterDutiesOpts{Epoch: 2})
	require.ErrorIs(t, err, client.ErrInvalidOptions)
}

func TestIzarProposerDuties(t *testing.T) {
	service, _ := izarTestServer(t)

	res, err := service.(client.IzarProposerDutiesProvider).IzarProposerDuties(t.Context(), &api.ProposerDutiesOpts{Epoch: 2})
	require.NoError(t, err)
	require.Len(t, res.Data, 2)
	require.Equal(t, "0x0d2b4c9610ca95e7e03fd1323f2298c840f08e20a9ddc4a79f3068076ca9a77043672b382e130ff9", res.Data[0].PubKey.String())

	filtered, err := service.(client.IzarProposerDutiesProvider).IzarProposerDuties(t.Context(), &api.ProposerDutiesOpts{
		Epoch:   2,
		Indices: []phase0.ValidatorIndex{res.Data[1].ValidatorIndex},
	})
	require.NoError(t, err)
	require.Len(t, filtered.Data, 1)
	require.Equal(t, res.Data[1].ValidatorIndex, filtered.Data[0].ValidatorIndex)
}

func TestIzarPTCDuties(t *testing.T) {
	service, _ := izarTestServer(t)

	res, err := service.(client.IzarPTCDutiesProvider).IzarPTCDuties(t.Context(), &api.PTCDutiesOpts{
		Epoch:   2,
		Indices: []phase0.ValidatorIndex{0, 1, 2, 3},
	})
	require.NoError(t, err)
	require.Len(t, res.Data, 4)
	require.Equal(t, uint64(1), uint64(res.Data[0].ValidatorIndex))
}

func TestSubmitIzarAttestations(t *testing.T) {
	service, requests := izarTestServer(t)

	attestation := &izar.SingleAttestation{
		CommitteeIndex: 0,
		AttesterIndex:  7,
		Data: &phase0.AttestationData{
			Slot:   68,
			Source: &phase0.Checkpoint{},
			Target: &phase0.Checkpoint{Epoch: 2},
		},
	}
	attestation.Signature[0] = 0xab

	err := service.(client.IzarAttestationsSubmitter).SubmitIzarAttestations(t.Context(), &api.SubmitIzarAttestationsOpts{
		Attestations: []*izar.SingleAttestation{attestation},
	})
	require.NoError(t, err)

	got := requests()
	require.Len(t, got, 1)
	require.Equal(t, "/eth/v2/beacon/pool/attestations", got[0].path)
	require.Equal(t, "izar", got[0].version)
	require.True(t, strings.HasPrefix(got[0].body, `[{"committee_index":"0","attester_index":"7"`), got[0].body)
	require.Contains(t, got[0].body, `"signature":"0xab`+strings.Repeat("00", izar.SignatureLength-1)+`"`)

	err = service.(client.IzarAttestationsSubmitter).SubmitIzarAttestations(t.Context(), &api.SubmitIzarAttestationsOpts{})
	require.ErrorIs(t, err, client.ErrInvalidOptions)
}

// izarPrysmServer serves the orb-devnet-2 captures in testdata/izar-orb2, from a Prysm v7.5.0 beacon node.
func izarPrysmServer(t *testing.T) (client.Service, func() []izarRequest) {
	t.Helper()

	return izarCaptureServer(t, "izar-orb2", "Prysm/v7.5.0-4d5752b (linux amd64)", "1472", map[string]string{
		"/eth/v1/config/spec":                        "spec.json",
		"/eth/v1/beacon/genesis":                     "genesis.json",
		"/eth/v1/config/fork_schedule":               "fork_schedule.json",
		"/eth/v1/beacon/states/finalized/validators": "validators_prysm.json",
		"/eth/v1/beacon/states/head/validators":      "validators_by_index_prysm.json",
		"/eth/v1/validator/duties/attester/46":       "attester_duties_e46.json",
		"/eth/v2/validator/duties/proposer/46":       "proposer_duties_e46.json",
		"/eth/v1/validator/duties/ptc/46":            "ptc_duties_e46.json",
		"/eth/v1/validator/attestation_data":         "attestation_data_s1472.json",
	})
}

// TestIzarPrysm decodes a Prysm beacon node's answers on orb-devnet-2: validator records without `version` and with
// `withdrawal_credentials`, bare 40-byte keys, duties, attestation data, the spec and the fork schedule.
func TestIzarPrysm(t *testing.T) {
	service, _ := izarPrysmServer(t)
	ctx := t.Context()

	spec, err := service.(client.SpecProvider).Spec(ctx, &api.SpecOpts{})
	require.NoError(t, err)
	require.Equal(t, uint64(0), spec.Data["IZAR_FORK_EPOCH"])
	require.Equal(t, phase0.Version{0xa0, 0x33, 0x50, 0x60}, spec.Data["IZAR_FORK_VERSION"])

	schedule, err := service.(client.ForkScheduleProvider).ForkSchedule(ctx, &api.ForkScheduleOpts{})
	require.NoError(t, err)
	require.Len(t, schedule.Data, 10)
	require.Equal(t, phase0.Version{0xa0, 0x33, 0x50, 0x60}, schedule.Data[9].CurrentVersion)

	key := testXMSSKey(t, "0x43f7a92aa152f066bdfb4fe17751912a90a174077adfce3bbb7ce7fed8803fd3a534e855f27889e3")
	vals, err := service.(client.IzarValidatorsProvider).IzarValidators(ctx, &api.IzarValidatorsOpts{
		State:   "finalized",
		PubKeys: []izar.XMSSPubKey{key},
	})
	require.NoError(t, err)
	require.Len(t, vals.Data, 1)
	v := vals.Data[38312]
	require.NotNil(t, v)
	require.Equal(t, key, v.Validator.PublicKey)
	require.Nil(t, v.Validator.Version, "Prysm sends no version")
	require.Equal(t, uint64(2033000000000), uint64(v.Validator.EffectiveBalance))
	require.Equal(t, uint64(8192000000000), uint64(v.Validator.MaxEffectiveBalance))
	require.Equal(t, "0xf1ee2f03a0db3e75fac832683e2b5da09a30522f6bf5a07d9c2843712c440ccb7f75cbd7728f739a", v.Validator.VRFRoot.String())

	head, err := service.(client.IzarValidatorsProvider).IzarValidators(ctx, &api.IzarValidatorsOpts{
		State:   "head",
		Indices: []phase0.ValidatorIndex{0},
	})
	require.NoError(t, err)
	require.Equal(t, "0xf710a41ebf2c07f843a397a889ef33447e14765bca08aa6791352699945ce60dcc9776785c62dfb0", head.Data[0].Validator.PublicKey.String())

	attesters, err := service.(client.IzarAttesterDutiesProvider).IzarAttesterDuties(ctx, &api.AttesterDutiesOpts{
		Epoch:   46,
		Indices: []phase0.ValidatorIndex{50, 51},
	})
	require.NoError(t, err)
	require.NotEmpty(t, attesters.Data)
	require.Equal(t, "0x37cdf5ab9a1a99d96bd685099ba7547890dd5575a76ba5febca1ae992c3f3d91068c7e53cdd44f96", attesters.Data[0].PubKey.String())
	require.Equal(t, phase0.Slot(1495), attesters.Data[0].Slot)

	proposers, err := service.(client.IzarProposerDutiesProvider).IzarProposerDuties(ctx, &api.ProposerDutiesOpts{Epoch: 46})
	require.NoError(t, err)
	require.Len(t, proposers.Data, 32)
	require.Equal(t, phase0.Slot(1472), proposers.Data[0].Slot)

	ptc, err := service.(client.IzarPTCDutiesProvider).IzarPTCDuties(ctx, &api.PTCDutiesOpts{
		Epoch:   46,
		Indices: []phase0.ValidatorIndex{50, 51},
	})
	require.NoError(t, err)
	require.Empty(t, ptc.Data)

	data, err := service.(client.AttestationDataProvider).AttestationData(ctx, &api.AttestationDataOpts{Slot: 1472})
	require.NoError(t, err)
	require.Equal(t, phase0.Epoch(46), data.Data.Target.Epoch)
	require.Equal(t, phase0.Epoch(45), data.Data.Source.Epoch)
}
