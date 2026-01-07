package logger

import (
	"log"
	"os"
)

var Logger *log.Logger

func Init() {
	Logger = log.New(os.Stdout, "[USER-MGMT] ", log.LstdFlags|log.Lshortfile)
}