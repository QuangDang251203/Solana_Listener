package main

import (
	"SolanaListener/config"
	"SolanaListener/internal/repo"
	"SolanaListener/internal/rpc"
	"SolanaListener/log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := log.NewLogger()
	defer logger.Sync()
	logger.Info("API started")
	cfg := config.LoadConfig()
	logger.Info("Connecting to DB: " + cfg.DBName + cfg.DBHost)
	repo, err := repo.NewSolanaRepositoryWithConfig(cfg)
	if err != nil {
		logger.Error("NewSolanaRepository error: " + err.Error())
		os.Exit(1)

	}
	logger.Info("Connected to DB")
	client := rpc.NewRPCClient(cfg.AlchemyWSURL, repo, logger)
	logger.Info("Using WebSocket URL: " + cfg.AlchemyWSURL)
	if err := client.EnsureConnected(); err != nil {
		logger.Error("Connect to repo, websocket, logger error: " + err.Error())
		os.Exit(1)
	}
	logger.Info("Connected to repo, websocket, logger")
	go client.ReadLoop()
	if pub := os.Getenv("WATCH_ACCOUNT_PUBKEY"); pub != "" {
		if err := client.SubscribeAccount(pub, "finalized", "base64"); err != nil {
			logger.Error("Subscribe Account error : " + err.Error())
		}
		logger.Info("pubkey: " + pub)
	}
	if prog := os.Getenv("WATCH_PROGRAM_ID"); prog != "" {
		if err := client.SubscribeProgram(prog, "finalized", "base64"); err != nil {
			logger.Error("SubscribeProgram error: " + err.Error())
		}
		logger.Info("ProgramId " + prog)
	}
	if lf := os.Getenv("WATCH_LOGS_FILTER"); lf != "" {
		if err := client.SubscribeLogs(lf, "finalized"); err != nil {
			logger.Error("SubscribeLogs error: " + err.Error())
		}
	}

	if sig := os.Getenv("WATCH_SIGNATURE"); sig != "" {
		if err := client.SubscribeSignature(sig, "finalized"); err != nil {
			logger.Error("SubscribeSignature error: " + err.Error())
		}
		logger.Info("Signature" + sig)
	}
	// Always subscribe slot for head updates (optional)
	if err := client.SubscribeSlot(); err != nil {
		logger.Error("SubscribeSlot error: " + err.Error())
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	logger.Info("Shutting down listener....")
	client.Close()
	time.Sleep(15 * time.Second)
}
