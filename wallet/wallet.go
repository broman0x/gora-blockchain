package wallet

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"strings"

	"gora-chain/utils"
)

func LoadOrGenerate(nodeID string) (ed25519.PrivateKey, ed25519.PublicKey, string) {
	filename := "node_gora.key"
	var seed []byte
	var err error

	if _, errStat := os.Stat(filename); os.IsNotExist(errStat) {
		seed = make([]byte, 32)
		_, _ = rand.Read(seed)
		seedHex := hex.EncodeToString(seed)
		_ = os.WriteFile(filename, []byte(seedHex), 0600)
		utils.LogSuccess("Wallet Baru: %s", filename)
	} else {
		data, _ := os.ReadFile(filename)
		seedHex := strings.TrimSpace(string(data))
		seed, err = hex.DecodeString(seedHex)
		if err != nil || len(seed) != 32 {
			log.Fatal("Key File Rusak.")
		}
	}

	privKey := ed25519.NewKeyFromSeed(seed)
	pubKey := privKey.Public().(ed25519.PublicKey)
	address := utils.GenerateAddress(pubKey)
	return privKey, pubKey, address
}
