package logger

import (
	"log"
	"os"
)

// Logger interface for application logging
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

type defaultLogger struct {
	infoLog  *log.Logger
	errorLog *log.Logger
	debugLog *log.Logger
	warnLog  *log.Logger
}

// New creates a new logger instance
func New() Logger {
	return &defaultLogger{
		infoLog:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLog: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		debugLog: log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
		warnLog:  log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

func (l *defaultLogger) Info(msg string, args ...interface{}) {
	l.infoLog.Printf(msg, args...)
}

func (l *defaultLogger) Error(msg string, args ...interface{}) {
	l.errorLog.Printf(msg, args...)
}

func (l *defaultLogger) Debug(msg string, args ...interface{}) {
	l.debugLog.Printf(msg, args...)
}

func (l *defaultLogger) Warn(msg string, args ...interface{}) {
	l.warnLog.Printf(msg, args...)
}
