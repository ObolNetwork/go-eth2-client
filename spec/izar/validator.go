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

	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// Validator is the Izar validator record: a leanXMSS public key and VRF root, and an execution address in place of
// withdrawal credentials.
type Validator struct {
	// Version is the validator's record version (3 for a leanXMSS validator; 0, 1 and 2 for a legacy validator on a
	// chain that crossed into Izar). Nil when the beacon node omits it, as Prysm does.
	Version                    *uint8
	PublicKey                  XMSSPubKey
	VRFRoot                    VRFRoot
	ExecutionAddress           bellatrix.ExecutionAddress
	MaxEffectiveBalance        phase0.Gwei
	EffectiveBalance           phase0.Gwei
	Slashed                    bool
	ActivationEligibilityEpoch phase0.Epoch
	ActivationEpoch            phase0.Epoch
	ExitEpoch                  phase0.Epoch
	WithdrawableEpoch          phase0.Epoch
}

// validatorFields are the fields a validator record must carry. `version` is optional: Prysm omits it.
var validatorFields = []string{
	"pubkey", "vrf_root", "execution_address", "max_effective_balance", "effective_balance", "slashed",
	"activation_eligibility_epoch", "activation_epoch", "exit_epoch", "withdrawable_epoch",
}

// validatorJSON is the spec representation of the struct.
type validatorJSON struct {
	Version                    *string                    `json:"version,omitempty"`
	PublicKey                  XMSSPubKey                 `json:"pubkey"`
	VRFRoot                    VRFRoot                    `json:"vrf_root"`
	ExecutionAddress           bellatrix.ExecutionAddress `json:"execution_address"`
	MaxEffectiveBalance        string                     `json:"max_effective_balance"`
	EffectiveBalance           string                     `json:"effective_balance"`
	Slashed                    bool                       `json:"slashed"`
	ActivationEligibilityEpoch string                     `json:"activation_eligibility_epoch"`
	ActivationEpoch            string                     `json:"activation_epoch"`
	ExitEpoch                  string                     `json:"exit_epoch"`
	WithdrawableEpoch          string                     `json:"withdrawable_epoch"`
}

// MarshalJSON implements json.Marshaler. It writes the 40-byte public key, and the version only when known.
func (v *Validator) MarshalJSON() ([]byte, error) {
	var version *string
	if v.Version != nil {
		formatted := strconv.FormatUint(uint64(*v.Version), 10)
		version = &formatted
	}

	return json.Marshal(&validatorJSON{
		Version:                    version,
		PublicKey:                  v.PublicKey,
		VRFRoot:                    v.VRFRoot,
		ExecutionAddress:           v.ExecutionAddress,
		MaxEffectiveBalance:        strconv.FormatUint(uint64(v.MaxEffectiveBalance), 10),
		EffectiveBalance:           strconv.FormatUint(uint64(v.EffectiveBalance), 10),
		Slashed:                    v.Slashed,
		ActivationEligibilityEpoch: strconv.FormatUint(uint64(v.ActivationEligibilityEpoch), 10),
		ActivationEpoch:            strconv.FormatUint(uint64(v.ActivationEpoch), 10),
		ExitEpoch:                  strconv.FormatUint(uint64(v.ExitEpoch), 10),
		WithdrawableEpoch:          strconv.FormatUint(uint64(v.WithdrawableEpoch), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler. The public key may be 40 bytes or zero-padded to 48 (Silver); the version
// may be absent and unknown fields (Prysm's withdrawal_credentials) are ignored.
func (v *Validator) UnmarshalJSON(input []byte) error {
	var data map[string]json.RawMessage
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	for _, field := range validatorFields {
		if _, ok := data[field]; !ok {
			return fmt.Errorf("%s missing", field)
		}
	}

	var raw validatorJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	v.Version = nil
	if raw.Version != nil {
		version, err := strconv.ParseUint(*raw.Version, 10, 8)
		if err != nil {
			return errors.Wrap(err, "invalid value for version")
		}

		parsed := uint8(version)
		v.Version = &parsed
	}

	v.PublicKey = raw.PublicKey
	v.VRFRoot = raw.VRFRoot
	v.ExecutionAddress = raw.ExecutionAddress
	v.Slashed = raw.Slashed

	for _, field := range []struct {
		name  string
		value string
		out   *uint64
	}{
		{"max effective balance", raw.MaxEffectiveBalance, (*uint64)(&v.MaxEffectiveBalance)},
		{"effective balance", raw.EffectiveBalance, (*uint64)(&v.EffectiveBalance)},
		{"activation eligibility epoch", raw.ActivationEligibilityEpoch, (*uint64)(&v.ActivationEligibilityEpoch)},
		{"activation epoch", raw.ActivationEpoch, (*uint64)(&v.ActivationEpoch)},
		{"exit epoch", raw.ExitEpoch, (*uint64)(&v.ExitEpoch)},
		{"withdrawable epoch", raw.WithdrawableEpoch, (*uint64)(&v.WithdrawableEpoch)},
	} {
		value, err := strconv.ParseUint(field.value, 10, 64)
		if err != nil {
			return errors.Wrapf(err, "invalid value for %s", field.name)
		}

		*field.out = value
	}

	return nil
}

// String returns a string version of the structure.
func (v *Validator) String() string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
