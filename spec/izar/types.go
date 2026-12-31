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

// Package izar holds the types of the Izar release of the beacon chain, which moves validator signatures from BLS to
// leanXMSS. Only the types a validator client needs for attestation duties are here.
package izar

import (
	"bytes"
	"encoding/hex"
	"fmt"

	"github.com/pkg/errors"
)

const (
	// PublicKeyLength is the length of a leanXMSS public key: the public parameter followed by the Merkle root.
	PublicKeyLength = 40
	// PaddedPublicKeyLength is the length of a leanXMSS public key as some beacon nodes write it in validator
	// records: eight zero bytes followed by the key, the width of a BLS public key.
	PaddedPublicKeyLength = 48
	// SignatureLength is the length of a leanXMSS signature.
	SignatureLength = 2264
	// VRFRootLength is the length of a VRF root.
	VRFRootLength = 40
)

// XMSSPubKey is a leanXMSS public key.
type XMSSPubKey [PublicKeyLength]byte

// XMSSSignature is a leanXMSS signature.
type XMSSSignature [SignatureLength]byte

// VRFRoot is the root of a validator's VRF tree.
type VRFRoot [VRFRootLength]byte

// IsZero returns true if the public key is zero.
func (p XMSSPubKey) IsZero() bool {
	return p == XMSSPubKey{}
}

// String returns the public key as 0x-prefixed hex.
func (p XMSSPubKey) String() string {
	return fmt.Sprintf("%#x", p[:])
}

// Format formats the public key.
func (p XMSSPubKey) Format(state fmt.State, v rune) {
	formatBytes(state, v, p[:], p.String())
}

// Padded returns the key as a 48-byte value: eight zero bytes followed by the key.
func (p XMSSPubKey) Padded() [PaddedPublicKeyLength]byte {
	var padded [PaddedPublicKeyLength]byte
	copy(padded[PaddedPublicKeyLength-PublicKeyLength:], p[:])

	return padded
}

// UnmarshalJSON implements json.Unmarshaler. It accepts the 40-byte key, or the 48-byte form with eight leading zero
// bytes that some beacon nodes use in validator records.
func (p *XMSSPubKey) UnmarshalJSON(input []byte) error {
	data, err := unmarshalHexString(input)
	if err != nil {
		return err
	}

	switch len(data) {
	case PublicKeyLength:
		copy(p[:], data)
	case PaddedPublicKeyLength:
		pad := PaddedPublicKeyLength - PublicKeyLength
		if !bytes.Equal(data[:pad], make([]byte, pad)) {
			return errors.New("48-byte public key not zero-padded")
		}

		copy(p[:], data[pad:])
	default:
		return errors.New("incorrect length")
	}

	return nil
}

// MarshalJSON implements json.Marshaler. It writes the 40-byte key.
func (p XMSSPubKey) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, `"%#x"`, p[:]), nil
}

// String returns the signature as 0x-prefixed hex.
func (s XMSSSignature) String() string {
	return fmt.Sprintf("%#x", s[:])
}

// Format formats the signature.
func (s XMSSSignature) Format(state fmt.State, v rune) {
	formatBytes(state, v, s[:], s.String())
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *XMSSSignature) UnmarshalJSON(input []byte) error {
	return unmarshalFixed(input, s[:])
}

// MarshalJSON implements json.Marshaler.
func (s XMSSSignature) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, `"%#x"`, s[:]), nil
}

// String returns the root as 0x-prefixed hex.
func (r VRFRoot) String() string {
	return fmt.Sprintf("%#x", r[:])
}

// Format formats the root.
func (r VRFRoot) Format(state fmt.State, v rune) {
	formatBytes(state, v, r[:], r.String())
}

// UnmarshalJSON implements json.Unmarshaler.
func (r *VRFRoot) UnmarshalJSON(input []byte) error {
	return unmarshalFixed(input, r[:])
}

// MarshalJSON implements json.Marshaler.
func (r VRFRoot) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, `"%#x"`, r[:]), nil
}

// formatBytes formats a byte value as the BLS types of this module do.
func formatBytes(state fmt.State, v rune, data []byte, str string) {
	format := string(v)
	switch v {
	case 's':
		fmt.Fprint(state, str)
	case 'x', 'X':
		if state.Flag('#') {
			format = "#" + format
		}

		fmt.Fprintf(state, "%"+format, data)
	default:
		fmt.Fprintf(state, "%"+format, data)
	}
}

// unmarshalHexString decodes a JSON string of 0x-prefixed hex.
func unmarshalHexString(input []byte) ([]byte, error) {
	if len(input) == 0 {
		return nil, errors.New("input missing")
	}

	if !bytes.HasPrefix(input, []byte{'"', '0', 'x'}) {
		return nil, errors.New("invalid prefix")
	}

	if !bytes.HasSuffix(input, []byte{'"'}) || len(input) < 4 {
		return nil, errors.New("invalid suffix")
	}

	digits := input[3 : len(input)-1]

	data := make([]byte, hex.DecodedLen(len(digits)))
	if _, err := hex.Decode(data, digits); err != nil {
		return nil, errors.Wrapf(err, "invalid value %s", string(digits))
	}

	return data, nil
}

// unmarshalFixed decodes a JSON string of 0x-prefixed hex into out, which it must fill exactly.
func unmarshalFixed(input []byte, out []byte) error {
	data, err := unmarshalHexString(input)
	if err != nil {
		return err
	}

	if len(data) != len(out) {
		return errors.New("incorrect length")
	}

	copy(out, data)

	return nil
}
