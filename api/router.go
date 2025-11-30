package api

import (
	"gora-chain/utils"
	"net/http"
	"time"
)

func LoggerMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// set header CORS
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)

		// log endpoint yang nggak spam
		if r.URL.Path != "/rpc/balance" && r.URL.Path != "/rpc/stats" {
			utils.LogInfo("%s %s | %v", r.Method, r.URL.Path, time.Since(start))
		}
	}
}

func SetupRoutes() {
	http.HandleFunc("/rpc/balance", LoggerMiddleware(HandleGetBalance))
	http.HandleFunc("/rpc/send", LoggerMiddleware(HandleSendTx))
	http.HandleFunc("/rpc/chain", LoggerMiddleware(HandleGetChain))
	http.HandleFunc("/rpc/stats", LoggerMiddleware(HandleGetStats))
	http.HandleFunc("/rpc/validate", LoggerMiddleware(HandleValidateKey))
	http.HandleFunc("/rpc/txs", LoggerMiddleware(HandleGetRecentTxs))
	http.HandleFunc("/rpc/history", LoggerMiddleware(HandleGetAddressHistory))
}
