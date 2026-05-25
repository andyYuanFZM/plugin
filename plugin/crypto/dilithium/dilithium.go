// Copyright Fuzamei Corp. 2018 All Rights Reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package dilithium CRYSTALS-Dilithium post-quantum signature driver
package dilithium

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/33cn/chain33/common/crypto"
	"github.com/cloudflare/circl/sign/dilithium/mode2"
)

const (
	// PrivateKeyLen Dilithium2 private key length (seed + public key)
	PrivateKeyLen = mode2.PrivateKeySize
	// PublicKeyLen Dilithium2 public key length
	PublicKeyLen = mode2.PublicKeySize
	// SignatureLen Dilithium2 signature length
	SignatureLen = mode2.SignatureSize

	// Name driver name
	Name = "dilithium"
	// ID crypto type ID (manual assign to avoid auto-gen conflicts)
	ID = 261
)

var (
	// ErrInvalidPrivKeyLen invalid private key length
	ErrInvalidPrivKeyLen = errors.New("invalid dilithium private key length")
	// ErrInvalidPubKeyLen invalid public key length
	ErrInvalidPubKeyLen = errors.New("invalid dilithium public key length")
	// ErrInvalidSignatureLen invalid signature length
	ErrInvalidSignatureLen = errors.New("invalid dilithium signature length")
)

func init() {
	crypto.Register(Name, &Driver{}, crypto.WithRegOptionTypeID(ID))
}

// Driver dilithium crypto driver
type Driver struct{}

// GenKey generates a new Dilithium2 key pair
func (d Driver) GenKey() (crypto.PrivKey, error) {
	pub, priv, err := mode2.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("dilithium GenKey: %w", err)
	}
	return &PrivKeyDilithium{
		key: priv.Bytes(),
		pub: pub.Bytes(),
	}, nil
}

// PrivKeyFromBytes deserializes a private key from bytes.
// Accepts either:
//   - 32 bytes: treated as a BIP44-compatible seed (use NewKeyFromSeed)
//   - PrivateKeySize bytes: treated as a full serialized key (use UnmarshalBinary)
func (d Driver) PrivKeyFromBytes(b []byte) (crypto.PrivKey, error) {
	var priv *mode2.PrivateKey
	var pub *mode2.PublicKey

	switch {
	case len(b) == mode2.SeedSize:
		// BIP44-derived 32-byte seed
		var seed [mode2.SeedSize]byte
		copy(seed[:], b)
		pub, priv = mode2.NewKeyFromSeed(&seed)
	case len(b) >= PrivateKeyLen:
		// Full serialized private key
		priv = &mode2.PrivateKey{}
		if err := priv.UnmarshalBinary(b); err != nil {
			return nil, fmt.Errorf("dilithium PrivKeyFromBytes: %w", err)
		}
		pub = priv.Public().(*mode2.PublicKey)
	default:
		return nil, ErrInvalidPrivKeyLen
	}

	return &PrivKeyDilithium{
		key: priv.Bytes(),
		pub: pub.Bytes(),
	}, nil
}

// PubKeyFromBytes deserializes a public key from bytes
func (d Driver) PubKeyFromBytes(b []byte) (crypto.PubKey, error) {
	if len(b) != PublicKeyLen {
		return nil, ErrInvalidPubKeyLen
	}
	pub := &mode2.PublicKey{}
	err := pub.UnmarshalBinary(b)
	if err != nil {
		return nil, fmt.Errorf("dilithium PubKeyFromBytes: %w", err)
	}
	return &PubKeyDilithium{key: pub.Bytes()}, nil
}

// SignatureFromBytes deserializes a signature from bytes
func (d Driver) SignatureFromBytes(b []byte) (crypto.Signature, error) {
	if len(b) != SignatureLen {
		return nil, ErrInvalidSignatureLen
	}
	return &SignatureDilithium{sig: b}, nil
}

// Validate validates msg with public key and signature
func (d Driver) Validate(msg, pub, sig []byte) error {
	return crypto.BasicValidation(d, msg, pub, sig)
}

// PrivKeyDilithium implements crypto.PrivKey
type PrivKeyDilithium struct {
	key []byte // serialized private key
	pub []byte // cached public key bytes
}

// Bytes returns the serialized private key
func (p *PrivKeyDilithium) Bytes() []byte {
	s := make([]byte, len(p.key))
	copy(s, p.key)
	return s
}

// Sign signs a message with the private key
func (p *PrivKeyDilithium) Sign(msg []byte) crypto.Signature {
	priv := &mode2.PrivateKey{}
	priv.UnmarshalBinary(p.key)

	sig := make([]byte, SignatureLen)
	mode2.SignTo(priv, msg, sig)
	return &SignatureDilithium{sig: sig}
}

// PubKey returns the public key derived from the private key
func (p *PrivKeyDilithium) PubKey() crypto.PubKey {
	return &PubKeyDilithium{key: p.pub}
}

// Equals checks whether two private keys are equal
func (p *PrivKeyDilithium) Equals(other crypto.PrivKey) bool {
	o, ok := other.(*PrivKeyDilithium)
	if !ok {
		return false
	}
	return bytes.Equal(p.key, o.key)
}

// String returns a safe string representation
func (p *PrivKeyDilithium) String() string {
	return "PrivKeyDilithium{*****}"
}

// PubKeyDilithium implements crypto.PubKey
type PubKeyDilithium struct {
	key []byte // serialized public key
}

// Bytes returns the serialized public key
func (p *PubKeyDilithium) Bytes() []byte {
	s := make([]byte, len(p.key))
	copy(s, p.key)
	return s
}

// VerifyBytes verifies a signature against a message
func (p *PubKeyDilithium) VerifyBytes(msg []byte, sig crypto.Signature) bool {
	s, ok := sig.(*SignatureDilithium)
	if !ok {
		return false
	}

	pub := &mode2.PublicKey{}
	if err := pub.UnmarshalBinary(p.key); err != nil {
		return false
	}

	return mode2.Verify(pub, msg, s.sig)
}

// KeyString returns the hex representation of the public key
func (p *PubKeyDilithium) KeyString() string {
	return fmt.Sprintf("%X", p.key)
}

// String returns a readable representation
func (p *PubKeyDilithium) String() string {
	return fmt.Sprintf("PubKeyDilithium{%X}", p.key[:16])
}

// Equals checks whether two public keys are equal
func (p *PubKeyDilithium) Equals(other crypto.PubKey) bool {
	o, ok := other.(*PubKeyDilithium)
	if !ok {
		return false
	}
	return bytes.Equal(p.key, o.key)
}

// SignatureDilithium implements crypto.Signature
type SignatureDilithium struct {
	sig []byte
}

// Bytes returns the serialized signature
func (s *SignatureDilithium) Bytes() []byte {
	b := make([]byte, len(s.sig))
	copy(b, s.sig)
	return b
}

// IsZero checks whether the signature is empty
func (s *SignatureDilithium) IsZero() bool {
	return len(s.sig) == 0
}

// String returns a readable representation
func (s *SignatureDilithium) String() string {
	return fmt.Sprintf("/%X.../", s.sig[:16])
}

// Equals checks whether two signatures are equal
func (s *SignatureDilithium) Equals(other crypto.Signature) bool {
	o, ok := other.(*SignatureDilithium)
	if !ok {
		return false
	}
	return bytes.Equal(s.sig, o.sig)
}
