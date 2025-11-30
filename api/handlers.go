package api

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gora-chain/core"
	"gora-chain/utils"
)

var Chain *core.Blockchain

func HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		JSONError(w, http.StatusBadRequest, "Missing address")
		return
	}
	JSONResponse(w, http.StatusOK, Chain.GetBalance(addr))
}

func HandleGetStats(w http.ResponseWriter, r *http.Request) {
	JSONResponse(w, http.StatusOK, Chain.GetStats())
}

func HandleGetChain(w http.ResponseWriter, r *http.Request) {
	lastBlock := Chain.GetLastBlock()
	var blocks []core.Block
	limit := 10 // Hanya ambil 10 block terbaru untuk UI
	count := 0
	for i := lastBlock.Index; i >= 0 && count < limit; i-- {
		data, err := Chain.DB.Get([]byte(fmt.Sprintf("blk:%d", i)), nil)
		if err == nil {
			var b core.Block
			json.Unmarshal(data, &b)
			blocks = append(blocks, b)
			count++
		}
	}
	JSONResponse(w, http.StatusOK, blocks)
}

// HandleGetRecentTxs: ambil transaksi user terbaru (skip reward/system)
func HandleGetRecentTxs(w http.ResponseWriter, r *http.Request) {
	// ambil 20 transaksi user terakhir
	txs := Chain.GetRecentTransactions(20)
	JSONResponse(w, http.StatusOK, txs)
}

// HandleGetAddressHistory: ambil riwayat transaksi untuk alamat
func HandleGetAddressHistory(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		JSONError(w, http.StatusBadRequest, "Missing address")
		return
	}
	// ambil 50 transaksi terakhir untuk alamat ini
	txs := Chain.GetAddressTransactions(addr, 50)
	JSONResponse(w, http.StatusOK, txs)
}

func HandleValidateKey(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key string `json:"key"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	seed, err := hex.DecodeString(body.Key)
	if err != nil || len(seed) != 32 {
		JSONError(w, http.StatusBadRequest, "Invalid Key")
		return
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	addr := utils.GenerateAddress(pub)

	JSONResponse(w, http.StatusOK, map[string]interface{}{"valid": true, "address": addr})
}

func HandleSendTx(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PrivateKey string  `json:"From"`
		To         string  `json:"To"`
		Symbol     string  `json:"Symbol"`
		Amount     float64 `json:"Amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		JSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// 1. Setup User Keys
	seed, err := hex.DecodeString(body.PrivateKey)
	if err != nil {
		JSONError(w, http.StatusBadRequest, "Private Key Format Error")
		return
	}
	userPriv := ed25519.NewKeyFromSeed(seed)
	userPub := userPriv.Public().(ed25519.PublicKey)
	userAddr := utils.GenerateAddress(userPub)

	// 2. Buat Transaksi
	txIDContent := fmt.Sprintf("%s%s%f%d", userAddr, body.To, body.Amount, time.Now().UnixNano())
	txID := fmt.Sprintf("%x", sha256.Sum256([]byte(txIDContent)))
	userSig := ed25519.Sign(userPriv, []byte(txID))

	tx := core.Transaction{
		ID:          txID,
		From:        userAddr,
		To:          body.To, // Bisa ke User lain ATAU ke rANativeDexContractV1
		Amount:      body.Amount,
		TokenSymbol: body.Symbol,
		Timestamp:   time.Now().Unix(),
		PubKey:      hex.EncodeToString(userPub),
		Signature:   hex.EncodeToString(userSig),
	}

	// 3. Submit ke Blockchain
	// Core Engine akan mendeteksi jika 'To' adalah contract address dan mengeksekusi logic Swap
	if _, err := Chain.AddTransaction(tx); err != nil {
		JSONError(w, http.StatusBadRequest, "Tx Gagal: "+err.Error())
		return
	}

	JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"tx_hash": tx.ID,
		"message": "Transaksi dikirim ke jaringan",
	})
}
