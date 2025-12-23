package logger

import (
	"log"
	"os"
)

type Logger struct {
	info  *log.Logger
	warn  *log.Logger
	err   *log.Logger
	debug *log.Logger
}

func New(env string) *Logger {
	flags := log.Ldate | log.Ltime | log.Lshortfile

	l := &Logger{
		info:  log.New(os.Stdout, "INFO:  ", flags),
		warn:  log.New(os.Stdout, "WARN:  ", flags),
		err:   log.New(os.Stderr, "ERROR: ", flags),
		debug: log.New(os.Stdout, "DEBUG: ", flags),
	}

	// Debug só em desenvolvimento
	if env != "development" {
		l.debug.SetOutput(os.NewFile(0, os.DevNull))
	}

	return l
}

func (l *Logger) Info(format string, v ...any) {
	l.info.Printf(format, v...)
}

func (l *Logger) Warn(format string, v ...any) {
	l.warn.Printf(format, v...)
}

func (l *Logger) Error(format string, v ...any) {
	l.err.Printf(format, v...)
}

func (l *Logger) Debug(format string, v ...any) {
	l.debug.Printf(format, v...)
}

func (l *Logger) Fatal(format string, v ...any) {
	l.err.Fatalf(format, v...)
}
