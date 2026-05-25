// Copyright Fuzamei Corp. 2018 All Rights Reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package dilithium

import (
	"bytes"
	"errors"

	"github.com/33cn/chain33/common"
	"github.com/33cn/chain33/common/address"
	"github.com/decred/base58"
	lru "github.com/hashicorp/golang-lru"
)

const (
	// QuantumAddressID quantum address type id (4, within range [0,8))
	QuantumAddressID = 4
	// QuantumAddrVer version byte for quantum addresses.
	// Uses 0x08 to produce base58 prefix "4..." — distinct from:
	//   0x00 → "1..." (BTC P2PKH), 0x05 → "3..." (BTC P2SH/multi-sig)
	QuantumAddrVer byte = 8
	// QuantumName driver name
	QuantumName = "quantum"
)

var (
	quantumAddrCache *lru.Cache
	// ErrInvalidQuantumAddr invalid quantum address format
	ErrInvalidQuantumAddr = errors.New("ErrInvalidQuantumAddr")
)

func init() {
	address.RegisterDriver(QuantumAddressID, &QuantumAddrDriver{}, 0)

	var err error
	quantumAddrCache, err = lru.New(10240)
	if err != nil {
		panic(err)
	}
}

// QuantumAddrDriver implements address.Driver for quantum-safe addresses
type QuantumAddrDriver struct{}

// PubKeyToAddr converts a Dilithium public key to a quantum address string.
// Uses SHA256(pubKey)[:20] + base58 with quantum version byte.
// Avoids RIPEMD160 which is vulnerable to quantum attacks.
func (q *QuantumAddrDriver) PubKeyToAddr(pubKey []byte) string {
	pubStr := string(pubKey)
	if value, ok := quantumAddrCache.Get(pubStr); ok {
		return value.(string)
	}
	addr := formatQuantumAddr(QuantumAddrVer, pubKey)
	quantumAddrCache.Add(pubStr, addr)
	return addr
}

// ValidateAddr validates a quantum address format
func (q *QuantumAddrDriver) ValidateAddr(addr string) error {
	return checkQuantumAddress(QuantumAddrVer, addr)
}

// GetName returns the driver name
func (q *QuantumAddrDriver) GetName() string {
	return QuantumName
}

// CryptoID returns the crypto type ID associated with this address driver.
// Used by wallet signing to select the correct crypto driver when addressID is specified.
func (q *QuantumAddrDriver) CryptoID() int32 {
	return ID
}

// ToString encodes raw bytes to quantum address string
func (q *QuantumAddrDriver) ToString(addr []byte) string {
	return encodeQuantumToString(QuantumAddrVer, addr)
}

// FromString decodes quantum address string to raw bytes
func (q *QuantumAddrDriver) FromString(addr string) ([]byte, error) {
	return decodeQuantumFromString(QuantumAddrVer, addr)
}

// FormatAddr returns canonical format (quantum addresses are case-sensitive base58, no-op)
func (q *QuantumAddrDriver) FormatAddr(addr string) string { return addr }

// formatQuantumAddr creates a base58-check encoded address.
// Format: version(1) + SHA256(pubKey)[:20](20) + checksum(4) = 25 bytes → base58.
func formatQuantumAddr(version byte, pubKey []byte) string {
	var ad [25]byte
	ad[0] = version
	hash := common.Sha256(pubKey)
	copy(ad[1:21], hash[:20])
	// checksum = first 4 bytes of double-SHA256 of version+payload
	cksum := common.Sha2Sum(ad[:21])
	copy(ad[21:25], cksum[:4])
	return base58.Encode(ad[:])
}

// checkQuantumAddress validates a base58-check encoded quantum address
func checkQuantumAddress(version byte, addr string) error {
	dec := base58.Decode(addr)
	if dec == nil {
		return address.ErrDecodeBase58
	}
	if len(dec) != 25 {
		return address.ErrAddressLength
	}
	if dec[0] != version {
		return address.ErrCheckVersion
	}
	sh := common.Sha2Sum(dec[:21])
	if !bytes.Equal(sh[:4], dec[21:25]) {
		return address.ErrCheckChecksum
	}
	return nil
}

// encodeQuantumToString encodes raw bytes to a quantum address string
func encodeQuantumToString(version byte, raw []byte) string {
	var ad [25]byte
	ad[0] = version
	if len(raw) > 20 {
		raw = raw[:20]
	}
	copy(ad[21-len(raw):], raw)
	cksum := common.Sha2Sum(ad[:21])
	copy(ad[21:25], cksum[:4])
	return base58.Encode(ad[:])
}

// decodeQuantumFromString decodes a quantum address string to raw bytes
func decodeQuantumFromString(version byte, addr string) ([]byte, error) {
	raw := base58.Decode(addr)
	if raw == nil {
		return nil, address.ErrDecodeBase58
	}
	if len(raw) != 25 {
		return nil, address.ErrAddressLength
	}
	sh := common.Sha2Sum(raw[:21])
	if !bytes.Equal(sh[:4], raw[21:25]) {
		return nil, address.ErrCheckChecksum
	}
	if raw[0] != version {
		return nil, address.ErrCheckVersion
	}
	return raw[1:21], nil
}
