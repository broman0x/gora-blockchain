package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gora-chain/api"
	"gora-chain/core"
	"gora-chain/utils"
	"gora-chain/wallet"
)

func main() {
	utils.InitLogger()

	port := flag.String("port", "8080", "Port Node")
	peer := flag.String("peer", "", "Peer Node URL")
	public := flag.String("public", "", "Public URL")
	dbPath := flag.String("db", "", "Lokasi DB")
	flag.Parse()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// 1. Load/generate wallet node
	priv, pub, addr := wallet.LoadOrGenerate(*port)
	fmt.Println(utils.ColorCyan + "================================================" + utils.ColorReset)
	fmt.Printf("🔑 NODE WALLET : %s\n", addr)
	fmt.Printf("🔌 PORT        : %s\n", *port)
	fmt.Printf("🏦 DEX CONTRACT: %s\n", core.SmartContractDexAddr)
	fmt.Println(utils.ColorCyan + "================================================" + utils.ColorReset)

	// 2. Init engine blockchain
	// DEX liquidity di-load otomatis di dalam fungsi ini
	chain := core.NewBlockchain(*port, *public, *peer, *dbPath, priv, pub, addr)

	api.Chain = chain

	// tangani graceful shutdown
	go func() {
		<-c
		fmt.Println("\n")
		utils.LogWarn("🛑 Stopping Node...")
		chain.Close()
		os.Exit(0)
	}()

	// 3. Mulai loop mining (heartbeat)
	go chain.StartMiningLoop()

	// 4. Start HTTP API
	api.SetupRoutes()
	utils.LogInfo("🚀 GoRa Network API Ready at http://localhost:%s", *port)

	server := &http.Server{
		Addr:         ":" + *port,
		Handler:      nil,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
