package logger

import (
	"log"
	"os"
)

// New 创建基础日志记录器。
func New(service string) *log.Logger {
	prefix := "[" + service + "] "
	return log.New(os.Stdout, prefix, log.LstdFlags|log.Lshortfile)
}

