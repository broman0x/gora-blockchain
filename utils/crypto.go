package utils

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/big"
)

const AddressPrefix = "rA"

var b58Alphabet = []byte("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz")

func Base58Encode(input []byte) string {
	var result []byte
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		result = append(result, b58Alphabet[mod.Int64()])
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	for _, b := range input {
		if b == 0x00 {
			result = append([]byte{b58Alphabet[0]}, result...)
		} else {
			break
		}
	}
	return string(result)
}

func GenerateAddress(pubKey ed25519.PublicKey) string {
	hash := sha256.Sum256(pubKey)
	addressRaw := hash[:20]
	firstSHA := sha256.Sum256(addressRaw)
	secondSHA := sha256.Sum256(firstSHA[:])
	checksum := secondSHA[:4]
	finalBytes := append(addressRaw, checksum...)
	return AddressPrefix + Base58Encode(finalBytes)
}

func FloatToBytes(val float64) []byte {
	bits := math.Float64bits(val)
	bytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(bytes, bits)
	return bytes
}

func BytesToFloat(b []byte) float64 {
	if len(b) == 0 { return 0 }
	bits := binary.LittleEndian.Uint64(b)
	return math.Float64frombits(bits)
}