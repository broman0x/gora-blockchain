package utils

import (
	"log"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
)

func InitLogger() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

func LogInfo(format string, v ...interface{}) {
	log.Printf(ColorBlue+"[INFO] "+ColorReset+format, v...)
}

func LogSuccess(format string, v ...interface{}) {
	log.Printf(ColorGreen+"[SUCCESS] "+ColorReset+format, v...)
}

func LogWarn(format string, v ...interface{}) {
	log.Printf(ColorYellow+"[WARN] "+ColorReset+format, v...)
}

func LogError(format string, v ...interface{}) {
	log.Printf(ColorRed+"[ERROR] "+ColorReset+format, v...)
}

func LogMiner(format string, v ...interface{}) {
	log.Printf(ColorPurple+"[MINER] "+ColorReset+format, v...)
}