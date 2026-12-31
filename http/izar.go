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

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	client "github.com/attestantio/go-eth2-client"
	"github.com/attestantio/go-eth2-client/api"
	apiv1izar "github.com/attestantio/go-eth2-client/api/v1/izar"
	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// IzarValidators provides the Izar validators, with their balance and status, for the given options. Unlike
// Validators it needs at least one index or public key: it never reads the whole state.
func (s *Service) IzarValidators(ctx context.Context,
	opts *api.IzarValidatorsOpts,
) (
	*api.Response[map[phase0.ValidatorIndex]*apiv1izar.Validator],
	error,
) {
	if err := s.assertIsActive(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if opts.State == "" {
		return nil, errors.Join(errors.New("no state specified"), client.ErrInvalidOptions)
	}

	if len(opts.Indices) == 0 && len(opts.PubKeys) == 0 {
		return nil, errors.Join(errors.New("no validator indices or public keys specified"), client.ErrInvalidOptions)
	}

	body := &validatorsBody{
		IDs:      make([]string, 0, len(opts.Indices)+len(opts.PubKeys)),
		Statuses: make([]string, 0, len(opts.ValidatorStates)),
	}
	for i := range opts.Indices {
		body.IDs = append(body.IDs, strconv.FormatUint(uint64(opts.Indices[i]), 10))
	}

	// Public keys go as the 40-byte key; beacon nodes also accept the 48-byte zero-padded form.
	for i := range opts.PubKeys {
		body.IDs = append(body.IDs, opts.PubKeys[i].String())
	}

	for i := range opts.ValidatorStates {
		body.Statuses = append(body.Statuses, opts.ValidatorStates[i].String())
	}

	reqData, err := json.Marshal(body)
	if err != nil {
		return nil, errors.Join(errors.New("failed to marshal request data"), err)
	}

	endpoint := fmt.Sprintf("/eth/v1/beacon/states/%s/validators", opts.State)

	httpResponse, err := s.post(ctx, endpoint, "", &opts.Common, bytes.NewReader(reqData), ContentTypeJSON, map[string]string{})
	if err != nil {
		return nil, errors.Join(errors.New("failed to request Izar validators"), err)
	}

	data, metadata, err := decodeJSONResponse(bytes.NewReader(httpResponse.body), []*apiv1izar.Validator{})
	if err != nil {
		return nil, err
	}

	mapData := make(map[phase0.ValidatorIndex]*apiv1izar.Validator, len(data))
	for _, validator := range data {
		if validator == nil {
			return nil, errors.New("received nil Izar validator")
		}

		mapData[validator.Index] = validator
	}

	return &api.Response[map[phase0.ValidatorIndex]*apiv1izar.Validator]{
		Data:     mapData,
		Metadata: metadata,
	}, nil
}

// IzarAttesterDuties obtains Izar attester duties: the validators of the epoch's attesting set among the given
// indices, with their slots.
func (s *Service) IzarAttesterDuties(ctx context.Context,
	opts *api.AttesterDutiesOpts,
) (
	*api.Response[[]*apiv1izar.AttesterDuty],
	error,
) {
	if err := s.assertIsSynced(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if len(opts.Indices) == 0 {
		return nil, errors.Join(errors.New("no validator indices specified"), client.ErrInvalidOptions)
	}

	endpoint := fmt.Sprintf("/eth/v1/validator/duties/attester/%d", opts.Epoch)

	data, metadata, err := postIzarDuties(ctx, s, endpoint, &opts.Common, opts.Indices, []*apiv1izar.AttesterDuty{})
	if err != nil {
		return nil, errors.Join(errors.New("failed to request Izar attester duties"), err)
	}

	slots := make([]phase0.Slot, 0, len(data))
	for _, duty := range data {
		if duty == nil {
			return nil, errors.New("received nil Izar attester duty")
		}

		slots = append(slots, duty.Slot)
	}

	if err := s.verifyDutySlots(ctx, "attester", opts.Epoch, slots); err != nil {
		return nil, err
	}

	return &api.Response[[]*apiv1izar.AttesterDuty]{
		Metadata: metadata,
		Data:     data,
	}, nil
}

// IzarProposerDuties obtains Izar proposer duties for an epoch from the v2 endpoint, filtered to the given indices if
// any.
func (s *Service) IzarProposerDuties(ctx context.Context,
	opts *api.ProposerDutiesOpts,
) (
	*api.Response[[]*apiv1izar.ProposerDuty],
	error,
) {
	if err := s.assertIsActive(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	endpoint := fmt.Sprintf("/eth/v2/validator/duties/proposer/%d", opts.Epoch)

	httpResponse, err := s.get(ctx, endpoint, "", &opts.Common, false)
	if err != nil {
		return nil, errors.Join(errors.New("failed to request Izar proposer duties"), err)
	}

	data, metadata, err := decodeJSONResponse(bytes.NewReader(httpResponse.body), []*apiv1izar.ProposerDuty{})
	if err != nil {
		return nil, err
	}

	data, err = s.filterSlotDuties(ctx, "proposer", opts.Epoch, data, opts.Indices)
	if err != nil {
		return nil, err
	}

	return &api.Response[[]*apiv1izar.ProposerDuty]{
		Metadata: metadata,
		Data:     data,
	}, nil
}

// IzarPTCDuties obtains Izar payload timeliness committee duties.
func (s *Service) IzarPTCDuties(ctx context.Context,
	opts *api.PTCDutiesOpts,
) (
	*api.Response[[]*apiv1izar.PTCDuty],
	error,
) {
	if err := s.assertIsSynced(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if len(opts.Indices) == 0 {
		return nil, errors.Join(errors.New("no validator indices specified"), client.ErrInvalidOptions)
	}

	endpoint := fmt.Sprintf("/eth/v1/validator/duties/ptc/%d", opts.Epoch)

	data, metadata, err := postIzarDuties(ctx, s, endpoint, &opts.Common, opts.Indices, []*apiv1izar.PTCDuty{})
	if err != nil {
		return nil, errors.Join(errors.New("failed to request Izar PTC duties"), err)
	}

	data, err = s.filterSlotDuties(ctx, "PTC", opts.Epoch, data, nil)
	if err != nil {
		return nil, err
	}

	return &api.Response[[]*apiv1izar.PTCDuty]{
		Metadata: metadata,
		Data:     data,
	}, nil
}

// SubmitIzarAttestations submits Izar single attestations to the v2 attestation pool, with the consensus version
// izar.
func (s *Service) SubmitIzarAttestations(ctx context.Context, opts *api.SubmitIzarAttestationsOpts) error {
	if err := s.assertIsSynced(ctx); err != nil {
		return err
	}

	if opts == nil {
		return client.ErrNoOptions
	}

	if len(opts.Attestations) == 0 {
		return errors.Join(errors.New("no attestations supplied"), client.ErrInvalidOptions)
	}

	for i := range opts.Attestations {
		if opts.Attestations[i] == nil || opts.Attestations[i].Data == nil {
			return errors.Join(errors.New("nil Izar attestation supplied"), client.ErrInvalidOptions)
		}
	}

	specJSON, err := json.Marshal(opts.Attestations)
	if err != nil {
		return errors.Join(errors.New("failed to marshal JSON"), err)
	}

	headers := map[string]string{"Eth-Consensus-Version": strings.ToLower(spec.DataVersionIzar.String())}
	if _, err := s.post(ctx,
		"/eth/v2/beacon/pool/attestations",
		"",
		&opts.Common,
		bytes.NewReader(specJSON),
		ContentTypeJSON,
		headers,
	); err != nil {
		return errors.Join(errors.New("failed to submit Izar attestations"), err)
	}

	return nil
}

// postIzarDuties posts validator indices, as the beacon API's quoted decimal strings, to a duties endpoint and
// decodes the duties.
func postIzarDuties[T any](ctx context.Context,
	s *Service,
	endpoint string,
	common *api.CommonOpts,
	indices []phase0.ValidatorIndex,
	res T,
) (T, map[string]any, error) {
	ids := make([]string, len(indices))
	for i := range indices {
		ids[i] = strconv.FormatUint(uint64(indices[i]), 10)
	}

	reqBody, err := json.Marshal(ids)
	if err != nil {
		return res, nil, errors.Join(errors.New("failed to marshal validator indices"), err)
	}

	httpResponse, err := s.post(ctx, endpoint, "", common, bytes.NewReader(reqBody), ContentTypeJSON, map[string]string{})
	if err != nil {
		return res, nil, err
	}

	return decodeJSONResponse(bytes.NewReader(httpResponse.body), res)
}

// filterSlotDuties checks that every duty is in the epoch and, if indices are given, keeps only their duties.
func (s *Service) filterSlotDuties(ctx context.Context,
	kind string,
	epoch phase0.Epoch,
	duties []*apiv1izar.SlotDuty,
	indices []phase0.ValidatorIndex,
) (
	[]*apiv1izar.SlotDuty,
	error,
) {
	slots := make([]phase0.Slot, 0, len(duties))
	for _, duty := range duties {
		if duty == nil {
			return nil, fmt.Errorf("received nil Izar %s duty", kind)
		}

		slots = append(slots, duty.Slot)
	}

	if err := s.verifyDutySlots(ctx, kind, epoch, slots); err != nil {
		return nil, err
	}

	if len(indices) == 0 {
		return duties, nil
	}

	wanted := make(map[phase0.ValidatorIndex]bool, len(indices))
	for _, index := range indices {
		wanted[index] = true
	}

	filtered := make([]*apiv1izar.SlotDuty, 0, len(duties))
	for _, duty := range duties {
		if wanted[duty.ValidatorIndex] {
			filtered = append(filtered, duty)
		}
	}

	return filtered, nil
}

// verifyDutySlots confirms that every duty slot falls in the requested epoch.
func (s *Service) verifyDutySlots(ctx context.Context, kind string, epoch phase0.Epoch, slots []phase0.Slot) error {
	slotsPerEpoch, err := s.SlotsPerEpoch(ctx)
	if err != nil {
		return errors.Join(errors.New("failed to obtain slots per epoch"), err)
	}

	return checkDutySlots(kind, epoch, slotsPerEpoch, slots)
}

// checkDutySlots is the pure check behind verifyDutySlots.
func checkDutySlots(kind string, epoch phase0.Epoch, slotsPerEpoch uint64, slots []phase0.Slot) error {
	if slotsPerEpoch == 0 {
		return errors.New("invalid slots per epoch 0")
	}

	startSlot := phase0.Slot(uint64(epoch) * slotsPerEpoch)
	endSlot := startSlot + phase0.Slot(slotsPerEpoch) - 1

	for _, slot := range slots {
		if slot < startSlot || slot > endSlot {
			return fmt.Errorf("received Izar %s duty for slot %d outside of range [%d,%d]", kind, slot, startSlot, endSlot)
		}
	}

	return nil
}
