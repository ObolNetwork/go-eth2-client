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

// Package izar holds the beacon API types of the Izar release whose public keys are leanXMSS keys.
package izar

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/attestantio/go-eth2-client/spec/izar"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// AttesterDuty is an Izar attester duty: a validator of the epoch's attesting set and its slot.
type AttesterDuty struct {
	// PubKey is the leanXMSS public key of the validator that should attest.
	PubKey izar.XMSSPubKey
	// Slot is the slot in which the validator should attest.
	Slot phase0.Slot
	// ValidatorIndex is the index of the validator that should attest.
	ValidatorIndex phase0.ValidatorIndex
	// CommitteeIndex is the index of the committee in which the attesting validator has been placed.
	CommitteeIndex phase0.CommitteeIndex
	// CommitteeLength is the length of the committee in which the attesting validator has been placed.
	CommitteeLength uint64
	// CommitteesAtSlot is the number of committees in the slot.
	CommitteesAtSlot uint64
	// ValidatorCommitteeIndex is the index of the validator in the list of validators in the committee.
	ValidatorCommitteeIndex uint64
}

type attesterDutyJSON struct {
	PubKey                  *izar.XMSSPubKey `json:"pubkey"`
	Slot                    string           `json:"slot"`
	ValidatorIndex          string           `json:"validator_index"`
	CommitteeIndex          string           `json:"committee_index"`
	CommitteeLength         string           `json:"committee_length"`
	CommitteesAtSlot        string           `json:"committees_at_slot"`
	ValidatorCommitteeIndex string           `json:"validator_committee_index"`
}

// MarshalJSON implements json.Marshaler.
func (a *AttesterDuty) MarshalJSON() ([]byte, error) {
	return json.Marshal(&attesterDutyJSON{
		PubKey:                  &a.PubKey,
		Slot:                    strconv.FormatUint(uint64(a.Slot), 10),
		ValidatorIndex:          strconv.FormatUint(uint64(a.ValidatorIndex), 10),
		CommitteeIndex:          strconv.FormatUint(uint64(a.CommitteeIndex), 10),
		CommitteeLength:         strconv.FormatUint(a.CommitteeLength, 10),
		CommitteesAtSlot:        strconv.FormatUint(a.CommitteesAtSlot, 10),
		ValidatorCommitteeIndex: strconv.FormatUint(a.ValidatorCommitteeIndex, 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *AttesterDuty) UnmarshalJSON(input []byte) error {
	var raw attesterDutyJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if raw.PubKey == nil {
		return errors.New("public key missing")
	}

	a.PubKey = *raw.PubKey

	return parseUints([]uintField{
		{"slot", raw.Slot, (*uint64)(&a.Slot)},
		{"validator index", raw.ValidatorIndex, (*uint64)(&a.ValidatorIndex)},
		{"committee index", raw.CommitteeIndex, (*uint64)(&a.CommitteeIndex)},
		{"committee length", raw.CommitteeLength, &a.CommitteeLength},
		{"committees at slot", raw.CommitteesAtSlot, &a.CommitteesAtSlot},
		{"validator committee index", raw.ValidatorCommitteeIndex, &a.ValidatorCommitteeIndex},
	})
}

// String returns a string version of the structure.
func (a *AttesterDuty) String() string {
	return jsonString(a)
}

// SlotDuty is an Izar duty that names a validator and a slot only: a proposer duty or a PTC duty.
type SlotDuty struct {
	// PubKey is the leanXMSS public key of the validator with the duty.
	PubKey izar.XMSSPubKey
	// Slot is the slot of the duty.
	Slot phase0.Slot
	// ValidatorIndex is the index of the validator with the duty.
	ValidatorIndex phase0.ValidatorIndex
}

// ProposerDuty is an Izar proposer duty.
type ProposerDuty = SlotDuty

// PTCDuty is an Izar payload timeliness committee duty.
type PTCDuty = SlotDuty

type slotDutyJSON struct {
	PubKey         *izar.XMSSPubKey `json:"pubkey"`
	Slot           string           `json:"slot"`
	ValidatorIndex string           `json:"validator_index"`
}

// MarshalJSON implements json.Marshaler.
func (d *SlotDuty) MarshalJSON() ([]byte, error) {
	return json.Marshal(&slotDutyJSON{
		PubKey:         &d.PubKey,
		Slot:           strconv.FormatUint(uint64(d.Slot), 10),
		ValidatorIndex: strconv.FormatUint(uint64(d.ValidatorIndex), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *SlotDuty) UnmarshalJSON(input []byte) error {
	var raw slotDutyJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if raw.PubKey == nil {
		return errors.New("public key missing")
	}

	d.PubKey = *raw.PubKey

	return parseUints([]uintField{
		{"slot", raw.Slot, (*uint64)(&d.Slot)},
		{"validator index", raw.ValidatorIndex, (*uint64)(&d.ValidatorIndex)},
	})
}

// String returns a string version of the structure.
func (d *SlotDuty) String() string {
	return jsonString(d)
}

// formatUint writes a decimal string.
func formatUint(v uint64) string {
	return strconv.FormatUint(v, 10)
}

type uintField struct {
	name  string
	value string
	out   *uint64
}

// parseUints parses decimal fields, each required.
func parseUints(fields []uintField) error {
	for _, field := range fields {
		if field.value == "" {
			return fmt.Errorf("%s missing", field.name)
		}

		value, err := strconv.ParseUint(field.value, 10, 64)
		if err != nil {
			return errors.Wrapf(err, "invalid value for %s", field.name)
		}

		*field.out = value
	}

	return nil
}

func jsonString(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
