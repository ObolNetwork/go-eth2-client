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

package izar

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// SingleAttestation is one validator's attestation in Izar, as submitted to the beacon node: the electra shape with a
// leanXMSS signature.
type SingleAttestation struct {
	CommitteeIndex phase0.CommitteeIndex
	AttesterIndex  phase0.ValidatorIndex
	Data           *phase0.AttestationData
	Signature      XMSSSignature
}

// singleAttestationJSON is the spec representation of the struct.
type singleAttestationJSON struct {
	CommitteeIndex string                  `json:"committee_index"`
	AttesterIndex  string                  `json:"attester_index"`
	Data           *phase0.AttestationData `json:"data"`
	Signature      *XMSSSignature          `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (a *SingleAttestation) MarshalJSON() ([]byte, error) {
	return json.Marshal(&singleAttestationJSON{
		CommitteeIndex: strconv.FormatUint(uint64(a.CommitteeIndex), 10),
		AttesterIndex:  strconv.FormatUint(uint64(a.AttesterIndex), 10),
		Data:           a.Data,
		Signature:      &a.Signature,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *SingleAttestation) UnmarshalJSON(input []byte) error {
	var raw singleAttestationJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if raw.CommitteeIndex == "" {
		return errors.New("committee index missing")
	}

	committeeIndex, err := strconv.ParseUint(raw.CommitteeIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for committee index")
	}

	if raw.AttesterIndex == "" {
		return errors.New("attester index missing")
	}

	attesterIndex, err := strconv.ParseUint(raw.AttesterIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for attester index")
	}

	if raw.Data == nil {
		return errors.New("data missing")
	}

	if raw.Signature == nil {
		return errors.New("signature missing")
	}

	a.CommitteeIndex = phase0.CommitteeIndex(committeeIndex)
	a.AttesterIndex = phase0.ValidatorIndex(attesterIndex)
	a.Data = raw.Data
	a.Signature = *raw.Signature

	return nil
}

// String returns a string version of the structure.
func (a *SingleAttestation) String() string {
	data, err := json.Marshal(a)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
