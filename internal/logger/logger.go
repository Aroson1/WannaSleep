package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
)

// Level represents the log level
type Level int

const (
	LevelQuiet Level = iota
	LevelNormal
	LevelVerbose
	LevelDebug
)

// Logger is a custom logger with verbosity control
type Logger struct {
	mu      sync.RWMutex
	level   Level
	verbose *log.Logger
	normal  *log.Logger
	quiet   *log.Logger
}

var (
	instance *Logger
	once     sync.Once
)

// Colors for terminal output
const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Dim     = "\033[2m"
	Bold    = "\033[1m"
)

// Get returns the singleton logger instance
func Get() *Logger {
	once.Do(func() {
		instance = &Logger{
			level:   LevelNormal,
			verbose: log.New(os.Stdout, "", log.LstdFlags),
			normal:  log.New(os.Stdout, "", 0),
			quiet:   log.New(io.Discard, "", 0),
		}
	})
	return instance
}

// SetVerbose enables or disables verbose logging
func (l *Logger) SetVerbose(verbose bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if verbose {
		l.level = LevelVerbose
	} else {
		l.level = LevelNormal
	}
}

// SetLevel sets the log level
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// GetLevel returns the current log level
func (l *Logger) GetLevel() Level {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.level
}

// IsVerbose returns true if verbose mode is enabled
func (l *Logger) IsVerbose() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.level >= LevelVerbose
}

// Verbose logs a message only in verbose mode
func (l *Logger) Verbose(format string, args ...interface{}) {
	if l.IsVerbose() {
		l.verbose.Printf(Dim+format+Reset, args...)
	}
}

// Debug logs a debug message (only in verbose mode)
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.IsVerbose() {
		l.verbose.Printf(Dim+"[DEBUG] "+format+Reset, args...)
	}
}

// Info logs an informational message
func (l *Logger) Info(format string, args ...interface{}) {
	fmt.Printf(Cyan+"ℹ"+Reset+" "+format+"\n", args...)
}

// Success logs a success message
func (l *Logger) Success(format string, args ...interface{}) {
	fmt.Printf(Green+"[+]"+Reset+" "+format+"\n", args...)
}

// Warning logs a warning message
func (l *Logger) Warning(format string, args ...interface{}) {
	fmt.Printf(Yellow+"[!]"+Reset+" "+format+"\n", args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	fmt.Printf(Red+"[x]"+Reset+" "+format+"\n", args...)
}

// Status logs a status update (always shown)
func (l *Logger) Status(format string, args ...interface{}) {
	fmt.Printf(Blue+"→"+Reset+" "+format+"\n", args...)
}

// Plain logs a plain message without formatting
func (l *Logger) Plain(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}

// SchedulerLog logs scheduler-related messages (only in verbose mode)
func (l *Logger) SchedulerLog(format string, args ...interface{}) {
	if l.IsVerbose() {
		l.verbose.Printf("[SCHEDULER] "+format, args...)
	}
}

// MongoLog logs MongoDB-related messages (only in verbose mode)
func (l *Logger) MongoLog(format string, args ...interface{}) {
	if l.IsVerbose() {
		l.verbose.Printf("[MONGODB] "+format, args...)
	}
}

// ZoomLog logs Zoom API-related messages (only in verbose mode)
func (l *Logger) ZoomLog(format string, args ...interface{}) {
	if l.IsVerbose() {
		l.verbose.Printf("[ZOOM] "+format, args...)
	}
}

// Convenience functions for package-level access

// Verbose logs a message only in verbose mode
func Verbose(format string, args ...interface{}) {
	Get().Verbose(format, args...)
}

// Debug logs a debug message
func Debug(format string, args ...interface{}) {
	Get().Debug(format, args...)
}

// Info logs an informational message
func Info(format string, args ...interface{}) {
	Get().Info(format, args...)
}

// Success logs a success message
func Success(format string, args ...interface{}) {
	Get().Success(format, args...)
}

// Warning logs a warning message
func Warning(format string, args ...interface{}) {
	Get().Warning(format, args...)
}

// Error logs an error message
func Error(format string, args ...interface{}) {
	Get().Error(format, args...)
}

// Status logs a status update
func Status(format string, args ...interface{}) {
	Get().Status(format, args...)
}

// SetVerbose enables or disables verbose mode
func SetVerbose(verbose bool) {
	Get().SetVerbose(verbose)
}

// IsVerbose returns true if verbose mode is enabled
func IsVerbose() bool {
	return Get().IsVerbose()
}
