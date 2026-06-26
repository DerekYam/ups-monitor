package hid

import (
	"log"
	"os"
	"path/filepath"
)

var hidLogger *log.Logger

func init() {
	exe, err := os.Executable()
	if err != nil {
		exe = "."
	}
	logDir := filepath.Dir(exe)
	logFile := filepath.Join(logDir, "ups-hid-debug.log")
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Printf("Failed to open HID debug log file: %v", err)
		return
	}
	hidLogger = log.New(f, "", log.Ltime|log.Lmicroseconds)
	hidLogger.Println("HID driver initialized")
}

func hidLog(format string, args ...interface{}) {
	if hidLogger != nil {
		hidLogger.Printf(format, args...)
	}
}
