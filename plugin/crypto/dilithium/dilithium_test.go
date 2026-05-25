// Copyright Fuzamei Corp. 2018 All Rights Reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package dilithium

import (
	"testing"

	"github.com/33cn/chain33/common/address"
	"github.com/33cn/chain33/common/crypto"
	"github.com/33cn/chain33/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenKeyAndSign tests key generation, signing, and verification
func TestGenKeyAndSign(t *testing.T) {
	drv := &Driver{}

	// 1. Generate key pair
	priv, err := drv.GenKey()
	require.NoError(t, err)
	require.NotNil(t, priv)

	pub := priv.PubKey()
	require.NotNil(t, pub)

	// 2. Sign a message
	msg := []byte("hello quantum world")
	sig := priv.Sign(msg)
	require.NotNil(t, sig)
	require.False(t, sig.IsZero())

	// 3. Verify with correct public key
	ok := pub.VerifyBytes(msg, sig)
	assert.True(t, ok, "valid signature should verify")

	// 4. Verify with tampered message should fail
	tamperedMsg := []byte("hello quantum world!")
	ok = pub.VerifyBytes(tamperedMsg, sig)
	assert.False(t, ok, "tampered message should not verify")

	// 5. Verify with tampered signature should fail
	sigBytes := sig.Bytes()
	sigBytes[0] ^= 0xFF
	tamperedSig, err := drv.SignatureFromBytes(sigBytes)
	require.NoError(t, err)
	ok = pub.VerifyBytes(msg, tamperedSig)
	assert.False(t, ok, "tampered signature should not verify")
}

// TestKeySerialization tests key bytes round-trip
func TestKeySerialization(t *testing.T) {
	drv := &Driver{}

	priv, err := drv.GenKey()
	require.NoError(t, err)

	// Serialize private key
	privBytes := priv.Bytes()
	assert.Equal(t, PrivateKeyLen, len(privBytes))

	// Deserialize private key
	priv2, err := drv.PrivKeyFromBytes(privBytes)
	require.NoError(t, err)
	assert.True(t, priv.Equals(priv2))

	// Serialize public key
	pub := priv.PubKey()
	pubBytes := pub.Bytes()
	assert.Equal(t, PublicKeyLen, len(pubBytes))

	// Deserialize public key
	pub2, err := drv.PubKeyFromBytes(pubBytes)
	require.NoError(t, err)
	assert.True(t, pub.Equals(pub2))

	// Verify signing works with deserialized key
	msg := []byte("test serialization")
	sig := priv2.Sign(msg)
	assert.True(t, pub2.VerifyBytes(msg, sig))
}

// TestSignatureSerialization tests signature bytes round-trip
func TestSignatureSerialization(t *testing.T) {
	drv := &Driver{}

	priv, err := drv.GenKey()
	require.NoError(t, err)

	msg := []byte("signature test")
	sig := priv.Sign(msg)

	sigBytes := sig.Bytes()
	assert.Equal(t, SignatureLen, len(sigBytes))

	// Deserialize signature
	sig2, err := drv.SignatureFromBytes(sigBytes)
	require.NoError(t, err)
	assert.True(t, sig.Equals(sig2))

	// Verify deserialized signature
	pub := priv.PubKey()
	assert.True(t, pub.VerifyBytes(msg, sig2))
}

// TestValidate tests the Validate method (used by CheckSign in consensus)
func TestValidate(t *testing.T) {
	drv := &Driver{}

	priv, err := drv.GenKey()
	require.NoError(t, err)

	msg := []byte("validate test message")
	pub := priv.PubKey()
	sig := priv.Sign(msg)

	err = drv.Validate(msg, pub.Bytes(), sig.Bytes())
	assert.NoError(t, err, "Validate should succeed for valid signature")

	// Invalid signature
	err = drv.Validate(msg, pub.Bytes(), make([]byte, SignatureLen))
	assert.Error(t, err, "Validate should fail for invalid signature")

	// Wrong public key
	priv2, _ := drv.GenKey()
	err = drv.Validate(msg, priv2.PubKey().Bytes(), sig.Bytes())
	assert.Error(t, err, "Validate should fail for wrong public key")
}

// TestInvalidKeyBytes tests error handling for invalid key bytes
func TestInvalidKeyBytes(t *testing.T) {
	drv := &Driver{}

	// Invalid private key
	_, err := drv.PrivKeyFromBytes([]byte("too short"))
	assert.Error(t, err)

	// Invalid public key
	_, err = drv.PubKeyFromBytes([]byte("too short for pubkey"))
	assert.Error(t, err)

	// Invalid signature
	_, err = drv.SignatureFromBytes([]byte("too short for signature"))
	assert.Error(t, err)
}

// TestQuantumAddress tests address generation and validation
func TestQuantumAddress(t *testing.T) {
	drv := &Driver{}

	priv, err := drv.GenKey()
	require.NoError(t, err)

	pub := priv.PubKey()
	pubBytes := pub.Bytes()

	// 1. Generate quantum address
	qdrv := &QuantumAddrDriver{}
	addr := qdrv.PubKeyToAddr(pubBytes)
	t.Logf("Quantum address: %s (len=%d)", addr, len(addr))
	assert.NotEmpty(t, addr)

	// 2. Same public key should produce same address
	addr2 := qdrv.PubKeyToAddr(pubBytes)
	assert.Equal(t, addr, addr2)

	// 3. Different public key should produce different address
	priv2, _ := drv.GenKey()
	addr3 := qdrv.PubKeyToAddr(priv2.PubKey().Bytes())
	assert.NotEqual(t, addr, addr3)

	// 4. Validate address format
	err = qdrv.ValidateAddr(addr)
	assert.NoError(t, err, "quantum address should be valid")

	// 5. Invalid addresses should fail
	assert.Error(t, qdrv.ValidateAddr("invalid"), "random string should be invalid")
	assert.Error(t, qdrv.ValidateAddr(""), "empty string should be invalid")

	// 6. Address type detection via CheckAddress
	err = address.CheckAddress(addr, -1)
	assert.NoError(t, err)

	// 7. GetAddressType
	addrType, err := address.GetAddressType(addr)
	assert.NoError(t, err)
	assert.Equal(t, int32(QuantumAddressID), addrType)
}

// TestAddressToStringFromString tests address string/bytes round-trip
func TestAddressToStringFromString(t *testing.T) {
	qdrv := &QuantumAddrDriver{}

	raw := []byte("test--20--byte-data!") // exactly 20 bytes
	require.Equal(t, 20, len(raw))

	addr := qdrv.ToString(raw)
	t.Logf("Address from raw bytes: %s", addr)

	decoded, err := qdrv.FromString(addr)
	require.NoError(t, err)
	assert.Equal(t, raw, decoded, "round-trip should preserve raw bytes")
}

// TestSignIDEncoding tests the sign ID encoding
func TestSignIDEncoding(t *testing.T) {
	// Encode signID from cryptoID and addressID
	signID := types.EncodeSignID(ID, QuantumAddressID)

	// Extract back
	cryptoID := types.ExtractCryptoID(signID)
	addrID := types.ExtractAddressID(signID)

	assert.Equal(t, int32(ID), cryptoID, "cryptoID should round-trip")
	assert.Equal(t, int32(QuantumAddressID), addrID, "addressID should round-trip")

	// Get sign name
	name := types.GetSignName("", int(signID))
	assert.Equal(t, Name, name, "GetSignName should return dilithium for our signID")
}

// TestDriverRegistration verifies the driver is properly registered
func TestDriverRegistration(t *testing.T) {
	// Load driver by name
	c, err := crypto.Load(Name, -1)
	require.NoError(t, err)
	require.NotNil(t, c)

	// Load driver by type ID
	c2, err := crypto.Load(types.GetSignName("", ID), -1)
	require.NoError(t, err)
	require.NotNil(t, c2)
}

// TestSeedDerivation tests BIP44-compatible key derivation from 32-byte seed
func TestSeedDerivation(t *testing.T) {
	drv := &Driver{}

	// Simulate BIP44-derived 32-byte seed
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}

	// Derive key from seed
	priv1, err := drv.PrivKeyFromBytes(seed)
	require.NoError(t, err)

	// Derive again from same seed - must be deterministic
	priv2, err := drv.PrivKeyFromBytes(seed)
	require.NoError(t, err)
	assert.True(t, priv1.Equals(priv2), "same seed should produce same key")

	// Different seed should produce different key
	seed[0] ^= 0xFF
	priv3, err := drv.PrivKeyFromBytes(seed)
	require.NoError(t, err)
	assert.False(t, priv1.Equals(priv3), "different seed should produce different key")

	// Verify signing works with seed-derived key
	msg := []byte("BIP44 seed test")
	sig := priv1.Sign(msg)
	assert.True(t, priv1.PubKey().VerifyBytes(msg, sig))

	t.Logf("Seed derivation OK: privKey=%d bytes, pubKey=%d bytes",
		len(priv1.Bytes()), len(priv1.PubKey().Bytes()))
}
func BenchmarkSign(b *testing.B) {
	drv := &Driver{}
	priv, _ := drv.GenKey()
	msg := []byte("benchmark message for dilithium signing")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = priv.Sign(msg)
	}
}

// BenchmarkVerify measures verification performance
func BenchmarkVerify(b *testing.B) {
	drv := &Driver{}
	priv, _ := drv.GenKey()
	msg := []byte("benchmark message for dilithium verification")
	sig := priv.Sign(msg)
	pub := priv.PubKey()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pub.VerifyBytes(msg, sig)
	}
}

// BenchmarkKeyGen measures key generation performance
func BenchmarkKeyGen(b *testing.B) {
	drv := &Driver{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = drv.GenKey()
	}
}
