package fly

import (
	"log"
	"os"
)

type Logger interface {
	Debug(format string, v ...any)
	Info(format string, v ...any)
	Warn(format string, v ...any)
	Error(format string, v ...any)
	Fatal(format string, v ...any)
}

type defaultLogger struct {
	logger *log.Logger
}

func newDefaultLogger() *defaultLogger {
	return &defaultLogger{
		logger: log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lmicroseconds),
	}
}

func (l *defaultLogger) Debug(format string, v ...any) {
	l.logger.Printf("\033[36m[DEBUG]\033[0m "+format, v...)
}

func (l *defaultLogger) Info(format string, v ...any) {
	l.logger.Printf("\033[32m[INFO]\033[0m "+format, v...)
}

func (l *defaultLogger) Warn(format string, v ...any) {
	l.logger.Printf("\033[33m[WARN]\033[0m "+format, v...)
}

func (l *defaultLogger) Error(format string, v ...any) {
	l.logger.Printf("\033[31m[ERROR]\033[0m "+format, v...)
}

func (l *defaultLogger) Fatal(format string, v ...any) {
	l.logger.Fatalf("\033[35m[FATAL]\033[0m "+format, v...)
}

var _ Logger = (*defaultLogger)(nil)
