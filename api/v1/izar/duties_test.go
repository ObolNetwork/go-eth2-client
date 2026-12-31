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
	"testing"

	apiv1izar "github.com/attestantio/go-eth2-client/api/v1/izar"
	"github.com/stretchr/testify/require"
)

func TestAttesterDutyJSON(t *testing.T) {
	// An attester duty from an orb-devnet-1 capture: the key is the bare 40 bytes.
	input := `{"pubkey":"0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136","slot":"74","validator_index":"0","committee_index":"0","committee_length":"8","committees_at_slot":"1","validator_committee_index":"0"}`

	var duty apiv1izar.AttesterDuty
	require.NoError(t, json.Unmarshal([]byte(input), &duty))
	require.Equal(t, uint64(74), uint64(duty.Slot))
	require.Equal(t, uint64(8), duty.CommitteeLength)

	out, err := json.Marshal(&duty)
	require.NoError(t, err)
	require.JSONEq(t, input, string(out))

	require.ErrorContains(t, json.Unmarshal([]byte(`{"slot":"74"}`), &duty), "public key missing")
	require.ErrorContains(t, json.Unmarshal([]byte(`{"pubkey":"0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136","slot":"74"}`), &duty), "validator index missing")
	// A BLS-width key is refused.
	require.ErrorContains(t, json.Unmarshal([]byte(`{"pubkey":"0xa99a76ed7796f7be22d5b7e85deeb7c5677e88e511e0b337618f8c4eb61349b4bf2d153f649f7b53359fe8b94a38e44c","slot":"74"}`), &duty), "not zero-padded")
}

func TestSlotDutyJSON(t *testing.T) {
	input := `{"pubkey":"0x0d2b4c9610ca95e7e03fd1323f2298c840f08e20a9ddc4a79f3068076ca9a77043672b382e130ff9","validator_index":"146","slot":"64"}`

	var duty apiv1izar.ProposerDuty
	require.NoError(t, json.Unmarshal([]byte(input), &duty))
	require.Equal(t, uint64(146), uint64(duty.ValidatorIndex))

	out, err := json.Marshal(&duty)
	require.NoError(t, err)
	require.JSONEq(t, input, string(out))
}

func TestValidatorJSON(t *testing.T) {
	input := `{"index":"0","balance":"8192000000000","status":"active_ongoing","validator":{"version":"0","pubkey":"0x00000000000000004e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136","vrf_root":"0x4a6bfa481e82e5d0a2ab2794ce7150f880c2706399b3eb255e1e6170ce8739f0c2078b053e28ee44","execution_address":"0xf39fd6e51aad88f6f4ce6ab8827279cfffb92266","max_effective_balance":"8192000000000","effective_balance":"8192000000000","slashed":false,"activation_eligibility_epoch":"0","activation_epoch":"0","exit_epoch":"18446744073709551615","withdrawable_epoch":"18446744073709551615"}}`

	var validator apiv1izar.Validator
	require.NoError(t, json.Unmarshal([]byte(input), &validator))
	require.Equal(t, "active_ongoing", validator.Status.String())
	require.Equal(t, "0x4e00db932b3a86747260810a5ee396d310585f275d572d91f69eceef12a9250771063381809a7136", validator.Validator.PublicKey.String())

	require.ErrorContains(t, json.Unmarshal([]byte(`{"index":"0","balance":"1","status":"active_ongoing"}`), &validator), "validator missing")
}
