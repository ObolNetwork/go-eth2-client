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

	apiv1 "github.com/attestantio/go-eth2-client/api/v1"
	"github.com/attestantio/go-eth2-client/spec/izar"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// Validator is an Izar validator with its index, balance and status, as the validators endpoint returns it.
type Validator struct {
	Index     phase0.ValidatorIndex
	Balance   phase0.Gwei
	Status    apiv1.ValidatorState
	Validator *izar.Validator
}

type validatorJSON struct {
	Index     string               `json:"index"`
	Balance   string               `json:"balance"`
	Status    apiv1.ValidatorState `json:"status"`
	Validator *izar.Validator      `json:"validator"`
}

// MarshalJSON implements json.Marshaler.
func (v *Validator) MarshalJSON() ([]byte, error) {
	return json.Marshal(&validatorJSON{
		Index:     formatUint(uint64(v.Index)),
		Balance:   formatUint(uint64(v.Balance)),
		Status:    v.Status,
		Validator: v.Validator,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *Validator) UnmarshalJSON(input []byte) error {
	var raw validatorJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if raw.Validator == nil {
		return errors.New("validator missing")
	}

	if err := parseUints([]uintField{
		{"index", raw.Index, (*uint64)(&v.Index)},
		{"balance", raw.Balance, (*uint64)(&v.Balance)},
	}); err != nil {
		return err
	}

	v.Status = raw.Status
	v.Validator = raw.Validator

	return nil
}

// String returns a string version of the structure.
func (v *Validator) String() string {
	return jsonString(v)
}
