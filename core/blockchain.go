package core

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"gora-chain/utils"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
)

// Alamat kontrak DEX native
const SmartContractDexAddr = "rANativeDexContractV1"

type Blockchain struct {
	PendingTransactions []Transaction
	Mutex               sync.RWMutex
	DB                  *leveldb.DB
	Peers               map[string]bool
	NodeAddress         string
	NodePort            string
	PrivateKey          ed25519.PrivateKey
	PublicKey           ed25519.PublicKey
	Address             string
	MiningInterval      time.Duration
}

func NewBlockchain(port, publicAddr, peerAddr, dbPath string, priv ed25519.PrivateKey, pub ed25519.PublicKey, addr string) *Blockchain {
	var finalDBPath string
	if dbPath != "" {
		finalDBPath = dbPath
	} else {
		finalDBPath = fmt.Sprintf("chaindata_gora")
	}

	db, err := leveldb.OpenFile(finalDBPath, nil)
	if err != nil {
		log.Fatalf("❌ FATAL: Gagal membuka database: %v", err)
	}

	bc := &Blockchain{
		PendingTransactions: []Transaction{},
		DB:                  db,
		Peers:               make(map[string]bool),
		NodePort:            port,
		NodeAddress:         publicAddr,
		PrivateKey:          priv,
		PublicKey:           pub,
		Address:             addr,
		MiningInterval:      5 * time.Second,
	}

	bc.InitDB()
	bc.EnsureDexLiquidity() // Pastikan DEX punya modal awal (Native Contract)

	if peerAddr != "" {
		go func() {
			time.Sleep(2 * time.Second)
			bc.SyncWithPeer(peerAddr)
		}()
	}

	return bc
}

func (bc *Blockchain) Close() {
	bc.DB.Close()
	utils.LogInfo("Database ditutup. Shutdown.")
}

// EnsureDexLiquidity: nge-setup likuiditas DEX kalau belum ada
func (bc *Blockchain) EnsureDexLiquidity() {
	// cek apakah DEX udah ada saldo
	dexBal := bc.getBalanceInternal(SmartContractDexAddr)
	if dexBal["GRA"] == 0 && dexBal["GMN"] == 0 {
		utils.LogInfo("⚙️ Initializing Native DEX Smart Contract...")
		// pre-mine khusus buat contract
		// SetBalance dipanggil untuk nge-set saldo awal
		bc.SetBalance(SmartContractDexAddr, "GRA", 500000.0)  // 500k GRA
		bc.SetBalance(SmartContractDexAddr, "GMN", 5000000.0) // 5jt GMN (rate awal 1:10)
		utils.LogSuccess("✅ DEX Contract Deployed at %s", SmartContractDexAddr)
	}
}

func (bc *Blockchain) InitDB() {
	exists, err := bc.DB.Has([]byte("sys:last_index"), nil)
	if err != nil {
		log.Fatal(err)
	}

	if !exists {
		utils.LogInfo("Membuat Genesis Block...")
		// createGenesisBlock ada di block.go
		bc.createGenesisBlock()
	} else {
		data, _ := bc.DB.Get([]byte("sys:last_index"), nil)
		idx, _ := strconv.Atoi(string(data))
		utils.LogInfo("Chain dimuat pada Height: #%d", idx)
	}
}

func (bc *Blockchain) StartMiningLoop() {
	utils.LogInfo("⛏️  Engine Mining dimulai (Target Heartbeat: %v)...", bc.MiningInterval)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	lastMineTime := time.Now()

	for range ticker.C {
		bc.Mutex.RLock()
		pendingCount := len(bc.PendingTransactions)
		bc.Mutex.RUnlock()

		timeSinceLast := time.Since(lastMineTime)
		shouldMine := false

		// aturan: langsung mine kalau ada tx, atau mine kosong kalau heartbeat lewat
		if pendingCount > 0 {
			shouldMine = true
		} else if timeSinceLast >= bc.MiningInterval {
			shouldMine = true
		}

		if shouldMine {
			bc.MineBlock()
			lastMineTime = time.Now()
		}
	}
}

// executeDexLogic: mesin AMM simpel (constant product x*y=k)
// dijalanin on-chain — kayak smart contract native
func (bc *Blockchain) executeDexLogic(tx Transaction) *Transaction {
	if tx.To != SmartContractDexAddr {
		return nil
	}

	bc.Mutex.RLock()
	dexBal := bc.getBalanceInternal(SmartContractDexAddr)
	bc.Mutex.RUnlock()

	var inputAmount float64 = tx.Amount
	var inputSymbol string = tx.TokenSymbol
	var outputSymbol string
	var outputAmount float64

	// tentuin pair
	if inputSymbol == "GRA" {
		outputSymbol = "GMN"
	} else if inputSymbol == "GMN" {
		outputSymbol = "GRA"
	} else {
		return nil // token nggak didukung
	}

	// cek reserve pool
	inputReserve := dexBal[inputSymbol]
	outputReserve := dexBal[outputSymbol]

	if inputReserve <= 0 || outputReserve <= 0 {
		utils.LogWarn("⚠️ DEX Contract Error: Insufficient Liquidity")
		return nil
	}

	// rumus AMM: dy = (y * dx) / (x + dx)
	outputAmount = (outputReserve * inputAmount) / (inputReserve + inputAmount)

	// bikin transaksi internal dari DEX ke user
	return &Transaction{
		ID:          fmt.Sprintf("swap_exec_%s", tx.ID[:8]),
		From:        SmartContractDexAddr,
		To:          tx.From,
		Amount:      outputAmount,
		TokenSymbol: outputSymbol,
		Timestamp:   time.Now().Unix(),
		PubKey:      "NATIVE_CONTRACT", // tandai ini tx sistem
		Signature:   "VALID",
	}
}

func (bc *Blockchain) MineBlock() {
	bc.Mutex.Lock()

	// 1. Ambil Pending TXs
	originalTxs := make([]Transaction, len(bc.PendingTransactions))
	copy(originalTxs, bc.PendingTransactions)
	bc.PendingTransactions = nil // Reset mempool

	bc.Mutex.Unlock()

	// 2. proses smart contract (DEX)
	// iterasi tx user, kalo ada yang ke DEX, generate tx balasan dari DEX
	var finalTxs []Transaction
	finalTxs = append(finalTxs, originalTxs...)

	for _, tx := range originalTxs {
		// Jalankan logic contract
		contractTx := bc.executeDexLogic(tx)
		if contractTx != nil {
			finalTxs = append(finalTxs, *contractTx)
			utils.LogInfo("🔄 Contract Executed: Swap %.2f %s -> %.2f %s (User: %s)",
				tx.Amount, tx.TokenSymbol, contractTx.Amount, contractTx.TokenSymbol, tx.From)
		}
	}

	prev := bc.GetLastBlock()
	newBlock := Block{
		Index:        prev.Index + 1,
		Timestamp:    time.Now().Format(time.RFC3339),
		Transactions: finalTxs,
		PrevHash:     prev.Hash,
		Validator:    bc.Address,
		Difficulty:   MiningDifficulty,
		Nonce:        0,
	}

	// 3. logic reward (anti inflasi)
	// miner cuma dapet reward kalo ada aktivitas user di block
	// kalo block kosong (heartbeat) reward = 0
	hasUserActivity := len(originalTxs) > 0

	if hasUserActivity {
		rewardTx := Transaction{
			ID:          fmt.Sprintf("reward_%d", newBlock.Index),
			From:        "system",
			To:          bc.Address,
			Amount:      RewardGRA,
			TokenSymbol: "GRA",
			Timestamp:   time.Now().Unix(),
		}
		newBlock.Transactions = append(newBlock.Transactions, rewardTx)
	}

	// 4. mining PoW (fungsi ada di block.go)
	MineBlockPoW(&newBlock)

	bc.Mutex.Lock()
	// SaveBlock ada di block.go
	bc.SaveBlock(newBlock)
	bc.Mutex.Unlock()

	// log biar keliatan bedanya block kosong vs block isi
	if len(newBlock.Transactions) > 0 {
		utils.LogSuccess("📦 Block #%d Mined with %d Txs (Reward: %v)", newBlock.Index, len(newBlock.Transactions), hasUserActivity)
	}

	go bc.BroadcastBlock(newBlock)
}

func (bc *Blockchain) AddTransaction(tx Transaction) (bool, error) {
	bc.Mutex.Lock()
	defer bc.Mutex.Unlock()

	// 1. Validasi Input Dasar
	if tx.Amount <= 0 {
		return false, errors.New("jumlah transfer tidak valid")
	}
	if tx.From == tx.To {
		return false, errors.New("pengirim dan penerima sama")
	}

	// 2. Validasi Crypto (Signature & Balance)
	// Kita skip validasi signature untuk SYSTEM transactions (seperti dari DEX Pool internal)
	isSystem := tx.From == "system" || tx.From == SmartContractDexAddr

	if !isSystem {
		if !bc.ValidateAddress(tx.To) {
			return false, errors.New("alamat tujuan tidak valid")
		}
		if !bc.ValidateAddress(tx.From) {
			return false, errors.New("alamat pengirim tidak valid")
		}

		// Verifikasi Signature Ed25519
		pubKeyBytes, err := hex.DecodeString(tx.PubKey)
		if err != nil || len(pubKeyBytes) != 32 {
			return false, errors.New("public key korup")
		}

		// Pastikan Address sesuai PubKey
		derivedAddr := utils.GenerateAddress(pubKeyBytes)
		if derivedAddr != tx.From {
			return false, errors.New("public key tidak cocok dengan alamat pengirim")
		}

		sigBytes, err := hex.DecodeString(tx.Signature)
		if err != nil || len(sigBytes) != 64 {
			return false, errors.New("signature korup")
		}

		if !ed25519.Verify(pubKeyBytes, []byte(tx.ID), sigBytes) {
			return false, errors.New("verifikasi signature gagal")
		}

		// Cek Saldo
		senderBal := bc.getBalanceInternal(tx.From) // Pake internal helper biar gak deadlock
		if senderBal[tx.TokenSymbol] < tx.Amount {
			return false, fmt.Errorf("saldo %s tidak mencukupi (Punya: %.2f, Butuh: %.2f)", tx.TokenSymbol, senderBal[tx.TokenSymbol], tx.Amount)
		}
	}

	// 3. Cek Duplikasi Mempool
	for _, t := range bc.PendingTransactions {
		if t.ID == tx.ID {
			return false, errors.New("transaksi duplikat (sedang pending)")
		}
	}

	// 4. Masukkan ke Mempool
	bc.PendingTransactions = append(bc.PendingTransactions, tx)
	utils.LogInfo("✅ Transaksi masuk Mempool: %s -> %s (%.2f %s)", tx.From, tx.To, tx.Amount, tx.TokenSymbol)
	return true, nil
}

func (bc *Blockchain) ValidateAddress(addr string) bool {
	return strings.HasPrefix(addr, utils.AddressPrefix) || addr == SmartContractDexAddr
}

func (bc *Blockchain) GetBalance(address string) map[string]float64 {
	bc.Mutex.RLock()
	defer bc.Mutex.RUnlock()
	return bc.getBalanceInternal(address)
}

func (bc *Blockchain) getBalanceInternal(address string) map[string]float64 {
	bal := map[string]float64{"GRA": 0, "GMN": 0}
	iter := bc.DB.NewIterator(util.BytesPrefix([]byte("bal:"+address+":")), nil)
	for iter.Next() {
		key := string(iter.Key())
		// Format key: bal:ADDRESS:SYMBOL
		parts := strings.Split(key, ":")
		if len(parts) == 3 {
			symbol := parts[2]
			bal[symbol] = utils.BytesToFloat(iter.Value())
		}
	}
	iter.Release()
	return bal
}

func (bc *Blockchain) GetLastBlock() Block {
	data, err := bc.DB.Get([]byte("sys:last_index"), nil)
	if err != nil {
		return Block{}
	}
	lastIdx := string(data)
	blockData, err := bc.DB.Get([]byte("blk:"+lastIdx), nil)
	if err != nil {
		return Block{}
	}
	var b Block
	if err := json.Unmarshal(blockData, &b); err != nil {
		return Block{}
	}
	return b
}

// Fungsi untuk mencari N transaksi terakhir (melewati blok kosong)
func (bc *Blockchain) GetRecentTransactions(limit int) []Transaction {
	var txs []Transaction
	lastBlock := bc.GetLastBlock()

	// Scan mundur dari block terakhir
	// Kita batasi scan max 1000 block ke belakang agar tidak terlalu berat
	maxDepth := 1000
	count := 0

	for i := lastBlock.Index; i >= 0 && count < maxDepth; i-- {
		data, err := bc.DB.Get([]byte(fmt.Sprintf("blk:%d", i)), nil)
		if err == nil {
			var b Block
			json.Unmarshal(data, &b)

			// Loop transaksi dalam block secara terbalik (dari yang paling baru di block itu)
			for j := len(b.Transactions) - 1; j >= 0; j-- {
				tx := b.Transactions[j]
				// Skip Reward transactions jika mau dashboard bersih (opsional)
				if tx.From != "system" {
					txs = append(txs, tx)
					if len(txs) >= limit {
						return txs
					}
				}
			}
		}
		count++
	}
	return txs
}

// Fungsi untuk mencari riwayat transaksi spesifik Address
func (bc *Blockchain) GetAddressTransactions(address string, limit int) []Transaction {
	var txs []Transaction
	lastBlock := bc.GetLastBlock()
	maxDepth := 2000 // Scan lebih dalam untuk history address

	for i := lastBlock.Index; i >= 0 && len(txs) < limit && (lastBlock.Index-i) < maxDepth; i-- {
		data, err := bc.DB.Get([]byte(fmt.Sprintf("blk:%d", i)), nil)
		if err == nil {
			var b Block
			json.Unmarshal(data, &b)

			for j := len(b.Transactions) - 1; j >= 0; j-- {
				tx := b.Transactions[j]
				// Cek apakah address terlibat sebagai Pengirim ATAU Penerima
				if tx.From == address || tx.To == address {
					txs = append(txs, tx)
				}
			}
		}
	}
	return txs
}

func (bc *Blockchain) BroadcastBlock(b Block) {
	// P2P Logic Here
}

func (bc *Blockchain) SyncWithPeer(peerUrl string) {
	bc.RegisterPeer(peerUrl)
}

func (bc *Blockchain) RegisterPeer(url string) {
	bc.Mutex.Lock()
	defer bc.Mutex.Unlock()
	if url != "" {
		bc.Peers[url] = true
	}
}
