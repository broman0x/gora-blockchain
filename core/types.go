package core

// Konstanta chain: tweakin buat testing
const (
	MiningDifficulty = 4         // tingkat kesulitan (buat testing)
	RewardGRA        = 50.0      // reward per block
	GenesisSupply    = 1000000.0 // supply awal
)

// Transaction: struktur transaksi
type Transaction struct {
	ID          string  `json:"id"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	Amount      float64 `json:"amount"`
	TokenSymbol string  `json:"token_symbol"`
	Timestamp   int64   `json:"timestamp"`
	Signature   string  `json:"signature"`
	PubKey      string  `json:"pub_key"`
}

// Block: struktur data block
type Block struct {
	Index        int           `json:"index"`
	Timestamp    string        `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Nonce        int           `json:"nonce"`
	Difficulty   int           `json:"difficulty"`
	Validator    string        `json:"validator"`
}

// ChainStats: statistik singkat jaringan
type ChainStats struct {
	Height         int     `json:"height"`
	TotalTx        int     `json:"total_tx"`
	ValidatorCount int     `json:"validator_count"`
	ContractCount  int     `json:"contract_count"`
	CirculatingGRA float64 `json:"circulating_gra"`
}
