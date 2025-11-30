package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gora-chain/utils"

	"github.com/syndtr/goleveldb/leveldb"
)

// Mining: loop untuk nyari nonce sampai dapet hash yang cocok (PoW)

func MineBlockPoW(b *Block) {
	target := strings.Repeat("0", b.Difficulty)
	start := time.Now()
	for {
		b.Hash = CalculateHash(*b)
		if strings.HasPrefix(b.Hash, target) {
			break
		}
		b.Nonce++
		if b.Nonce%100 == 0 {
			time.Sleep(1 * time.Microsecond)
		}
	}
	utils.LogMiner("Block #%d Mined! Hash: %s... (Time: %v)", b.Index, b.Hash[:8], time.Since(start))
}

func CalculateHash(b Block) string {
	// CalculateHash: ngitung hash SHA256 dari isi block
	record := fmt.Sprintf("%d%s%s%v%d%d", b.Index, b.Timestamp, b.PrevHash, b.Transactions, b.Nonce, b.Difficulty)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

// Bikin block & simpen ke DB (LevelDB)

// createGenesisBlock: bikin genesis block, set saldo awal, terus simpen
func (bc *Blockchain) createGenesisBlock() {
	genesisTx := Transaction{
		ID:          "genesis_tx",
		From:        "system",
		To:          bc.Address,
		Amount:      GenesisSupply,
		TokenSymbol: "GRA",
		Timestamp:   time.Now().Unix(),
	}
	bc.SetBalance(bc.Address, "GRA", GenesisSupply)

	genesisBlock := Block{
		Index:        0,
		Timestamp:    time.Now().Format(time.RFC3339),
		Transactions: []Transaction{genesisTx},
		PrevHash:     strings.Repeat("0", 64),
		Validator:    "Genesis",
		Difficulty:   MiningDifficulty,
		Nonce:        0,
	}
	MineBlockPoW(&genesisBlock)
	bc.SaveBlock(genesisBlock)
}

// SaveBlock: simpen block ke LevelDB, update counter tx dan saldo
func (bc *Blockchain) SaveBlock(b Block) {
	batch := new(leveldb.Batch)
	blockJSON, _ := json.Marshal(b)
	batch.Put([]byte(fmt.Sprintf("blk:%d", b.Index)), blockJSON)
	batch.Put([]byte("sys:last_index"), []byte(strconv.Itoa(b.Index)))

	// Update jumlah total transaksi
	txCountData, _ := bc.DB.Get([]byte("sys:total_tx"), nil)
	currentTxCount := 0
	if txCountData != nil {
		currentTxCount, _ = strconv.Atoi(string(txCountData))
	}
	currentTxCount += len(b.Transactions)
	batch.Put([]byte("sys:total_tx"), []byte(strconv.Itoa(currentTxCount)))

	// Update saldo pake updateBalanceSafe
	for _, tx := range b.Transactions {
		txJSON, _ := json.Marshal(tx)
		batch.Put([]byte("tx:"+tx.ID), txJSON)
		bc.updateBalanceSafe(tx.From, tx.TokenSymbol, -tx.Amount)
		bc.updateBalanceSafe(tx.To, tx.TokenSymbol, tx.Amount)
	}

	if err := bc.DB.Write(batch, nil); err != nil {
		utils.LogError("Gagal menyimpan block: %v", err)
		return
	}
	utils.LogSuccess("Block #%d Persisted (Tx: %d)", b.Index, len(b.Transactions))
}

// updateBalanceSafe: ubah saldo di DB, skip kalo alamat 'system'
func (bc *Blockchain) updateBalanceSafe(address, symbol string, change float64) {
	if address == "system" {
		return
	}
	key := []byte(fmt.Sprintf("bal:%s:%s", address, symbol))
	var current float64 = 0
	val, err := bc.DB.Get(key, nil)
	if err == nil {
		current = utils.BytesToFloat(val)
	}
	newBal := current + change
	bc.DB.Put(key, utils.FloatToBytes(newBal), nil)
}

// SetBalance: set saldo langsung (dipakai buat Genesis)
func (bc *Blockchain) SetBalance(address, symbol string, amount float64) {
	key := []byte(fmt.Sprintf("bal:%s:%s", address, symbol))
	bc.DB.Put(key, utils.FloatToBytes(amount), nil)
}

// GetStats: ambil statistik chain sekarang (height, total tx, supply, dll)
func (bc *Blockchain) GetStats() ChainStats {
	lastBlock := bc.GetLastBlock()
	txCountData, _ := bc.DB.Get([]byte("sys:total_tx"), nil)
	totalTx := 0
	if txCountData != nil {
		totalTx, _ = strconv.Atoi(string(txCountData))
	}
	// Circulating Supply = Genesis Supply + Block Rewards
	currentSupply := GenesisSupply + (float64(lastBlock.Index) * RewardGRA)
	return ChainStats{
		Height:         lastBlock.Index,
		TotalTx:        totalTx,
		ValidatorCount: 1 + len(bc.Peers),
		ContractCount:  0,
		CirculatingGRA: currentSupply,
	}
}
