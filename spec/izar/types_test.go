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

package izar_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/izar"
	"github.com/stretchr/testify/require"
)

const (
	// testKey is a validator's leanXMSS key from an orb-devnet-1 capture.
	testKey = "0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136"
	// testValidator is that validator's record, with the key zero-padded to 48 bytes as the beacon node wrote it.
	testValidator = `{"version":"0","pubkey":"0x00000000000000004e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136","vrf_root":"0x4a6bfa481e82e5d0a2ab2794ce7150f880c2706399b3eb255e1e6170ce8739f0c2078b053e28ee44","execution_address":"0xf39fd6e51aad88f6f4ce6ab8827279cfffb92266","max_effective_balance":"8192000000000","effective_balance":"8192000000000","slashed":false,"activation_eligibility_epoch":"0","activation_epoch":"0","exit_epoch":"18446744073709551615","withdrawable_epoch":"18446744073709551615"}`
)

func TestXMSSPubKeyJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		err   string
	}{
		{name: "Bare", input: `"` + testKey + `"`},
		{name: "Padded", input: `"0x0000000000000000` + testKey[2:] + `"`},
		{name: "PaddedNotZero", input: `"0x0000000000000001` + testKey[2:] + `"`, err: "48-byte public key not zero-padded"},
		{name: "Short", input: `"` + testKey[:len(testKey)-2] + `"`, err: "incorrect length"},
		{name: "BLSWidthNotPadded", input: `"0x` + strings.Repeat("11", 48) + `"`, err: "48-byte public key not zero-padded"},
		{name: "NoPrefix", input: `"` + testKey[2:] + `"`, err: "invalid prefix"},
		{name: "NotHex", input: `"0x` + strings.Repeat("zz", 40) + `"`, err: "invalid value"},
		{name: "Number", input: `42`, err: "invalid prefix"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var key izar.XMSSPubKey

			err := json.Unmarshal([]byte(test.input), &key)
			if test.err != "" {
				require.ErrorContains(t, err, test.err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testKey, key.String())

			// It always writes the 40-byte key.
			out, err := json.Marshal(key)
			require.NoError(t, err)
			require.Equal(t, `"`+testKey+`"`, string(out))
		})
	}
}

func TestXMSSPubKeyPadded(t *testing.T) {
	var key izar.XMSSPubKey
	require.NoError(t, json.Unmarshal([]byte(`"`+testKey+`"`), &key))

	padded := key.Padded()
	require.Equal(t, make([]byte, 8), padded[:8])
	require.Equal(t, key[:], padded[8:])
	require.False(t, key.IsZero())
	require.True(t, izar.XMSSPubKey{}.IsZero())
}

func TestXMSSSignatureJSON(t *testing.T) {
	signature := "0x" + strings.Repeat("ab", izar.SignatureLength)

	var sig izar.XMSSSignature
	require.NoError(t, json.Unmarshal([]byte(`"`+signature+`"`), &sig))
	require.Equal(t, signature, sig.String())

	out, err := json.Marshal(sig)
	require.NoError(t, err)
	require.Equal(t, `"`+signature+`"`, string(out))

	// A BLS signature is the wrong length.
	require.ErrorContains(t, json.Unmarshal([]byte(`"0x`+strings.Repeat("ab", 96)+`"`), &sig), "incorrect length")
}

func TestValidatorJSON(t *testing.T) {
	var validator izar.Validator
	require.NoError(t, json.Unmarshal([]byte(testValidator), &validator))
	require.Equal(t, testKey, validator.PublicKey.String())
	require.Equal(t, "0x4a6bfa481e82e5d0a2ab2794ce7150f880c2706399b3eb255e1e6170ce8739f0c2078b053e28ee44", validator.VRFRoot.String())
	require.Equal(t, uint64(8192000000000), uint64(validator.MaxEffectiveBalance))
	require.Equal(t, uint64(18446744073709551615), uint64(validator.ExitEpoch))

	// It writes the 40-byte key; everything else round-trips (the execution address with its EIP-55 checksum).
	out, err := json.Marshal(&validator)
	require.NoError(t, err)
	require.Equal(t, strings.Replace(testValidator, "0x0000000000000000"+testKey[2:], testKey, 1), strings.ToLower(string(out)))

	var missing map[string]any
	require.NoError(t, json.Unmarshal([]byte(testValidator), &missing))
	delete(missing, "vrf_root")
	input, err := json.Marshal(missing)
	require.NoError(t, err)
	require.ErrorContains(t, json.Unmarshal(input, &validator), "vrf_root missing")
}

func TestSingleAttestationJSON(t *testing.T) {
	input := `{"committee_index":"0","attester_index":"7","data":{"slot":"68","index":"0","beacon_block_root":"0x72d4baa6caa25659448b2c5c919db08a034c24b0acae606ec8c69024db7689a1","source":{"epoch":"0","root":"0x0000000000000000000000000000000000000000000000000000000000000000"},"target":{"epoch":"2","root":"0xd143f2513f2f9609dab2287caffdf3686c8d47758878d34078ef49d7183a3654"}},"signature":"0x` + strings.Repeat("cd", izar.SignatureLength) + `"}`

	var attestation izar.SingleAttestation
	require.NoError(t, json.Unmarshal([]byte(input), &attestation))
	require.Equal(t, uint64(7), uint64(attestation.AttesterIndex))
	require.Equal(t, uint64(68), uint64(attestation.Data.Slot))

	out, err := json.Marshal(&attestation)
	require.NoError(t, err)
	require.JSONEq(t, input, string(out))

	noSignature := input[:strings.Index(input, `,"signature"`)] + "}"
	require.ErrorContains(t, json.Unmarshal([]byte(noSignature), &attestation), "signature missing")
}

// TestValidatorJSONPrysm decodes Prysm's record (orb-devnet-2): no version, an extra withdrawal_credentials, a bare
// 40-byte key. The version stays unknown and is not written back.
func TestValidatorJSONPrysm(t *testing.T) {
	const prysm = `{"pubkey":"0x43f7a92aa152f066bdfb4fe17751912a90a174077adfce3bbb7ce7fed8803fd3a534e855f27889e3",` +
		`"withdrawal_credentials":"0x010000000000000000000000454b0ea7d8ad3c56d0cf2e44ed97b2feab4d7af2",` +
		`"effective_balance":"2033000000000","slashed":false,"activation_eligibility_epoch":"0","activation_epoch":"0",` +
		`"exit_epoch":"18446744073709551615","withdrawable_epoch":"18446744073709551615",` +
		`"vrf_root":"0xf1ee2f03a0db3e75fac832683e2b5da09a30522f6bf5a07d9c2843712c440ccb7f75cbd7728f739a",` +
		`"execution_address":"0x454b0ea7d8ad3c56d0cf2e44ed97b2feab4d7af2","max_effective_balance":"8192000000000"}`

	var validator izar.Validator
	require.NoError(t, json.Unmarshal([]byte(prysm), &validator))
	require.Nil(t, validator.Version)
	require.Equal(t, "0x43f7a92aa152f066bdfb4fe17751912a90a174077adfce3bbb7ce7fed8803fd3a534e855f27889e3", validator.PublicKey.String())

	out, err := json.Marshal(&validator)
	require.NoError(t, err)
	require.NotContains(t, string(out), `"version"`)

	var withVersion map[string]any
	require.NoError(t, json.Unmarshal([]byte(prysm), &withVersion))
	withVersion["version"] = "3"
	input, err := json.Marshal(withVersion)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(input, &validator))
	require.NotNil(t, validator.Version)
	require.Equal(t, uint8(3), *validator.Version)
}
