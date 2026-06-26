package hid

import "log"

var hidLogger *log.Logger

func hidLog(format string, args ...interface{}) {
	if hidLogger != nil {
		hidLogger.Printf(format, args...)
	}
}
