// Package goyujin provides a flexible audit logging system for Go applications
package goyujin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger is the main audit logger interface
type Logger interface {
	Log(ctx context.Context, entry Entry) error
	LogWithOptions(ctx context.Context, opts LogOptions) error
	Close() error
	Stats() Stats
}

// Entry represents a log entry
type Entry struct {
	Timestamp      time.Time   `json:"timestamp"`
	UserID         string      `json:"user_id"`
	Action         string      `json:"action"`
	Response       int         `json:"response"`
	Error          *string     `json:"error,omitempty"`
	Parameters     string      `json:"parameters,omitempty"`
	Query          string      `json:"query,omitempty"`
	Body           interface{} `json:"body,omitempty"`
	AdditionalInfo string      `json:"additional_info,omitempty"`
	TraceID        string      `json:"trace_id,omitempty"`
	SessionID      string      `json:"session_id,omitempty"`
	IP             string      `json:"ip,omitempty"`
	UserAgent      string      `json:"user_agent,omitempty"`
	Method         string      `json:"method,omitempty"`
	Path           string      `json:"path,omitempty"`
	Duration       int64       `json:"duration_ms,omitempty"`
}

// LogOptions provides a simpler interface for common logging
type LogOptions struct {
	UserID   string
	Action   string
	Response int
	Error    error
	Data     map[string]interface{}
	QueryB64 bool
}

// Stats contains statistics about the logger
type Stats struct {
	TotalFiles   int        `json:"total_files"`
	TotalSizeMB  float64    `json:"total_size_mb"`
	LogDirectory string     `json:"log_directory"`
	OldestLog    *time.Time `json:"oldest_log,omitempty"`
	NewestLog    *time.Time `json:"newest_log,omitempty"`
}

// Config holds the logger configuration
type Config struct {
	LogDir            string        `json:"log_dir"`
	LogFileLifetime   time.Duration `json:"log_file_lifetime"`
	MaxLogSize        int64         `json:"max_log_size"`
	TimeZone          string        `json:"timezone"`
	RotateDaily       bool          `json:"rotate_daily"`
	AsyncWrite        bool          `json:"async_write"`
	BufferSize        int           `json:"buffer_size"`
	EnableCompression bool          `json:"enable_compression"`
	DateFormat        string        `json:"date_format"`
	FilePrefix        string        `json:"file_prefix"`
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		LogDir:          "./logs",
		LogFileLifetime: 72 * time.Hour,
		MaxLogSize:      100 * 1024 * 1024, // 100MB
		TimeZone:        "UTC",
		RotateDaily:     true,
		AsyncWrite:      false,
		BufferSize:      100,
		DateFormat:      "2006-01-02",
		FilePrefix:      "audit",
	}
}

// goyujinLogger is the default implementation
type goyujinLogger struct {
	config     *Config
	mu         sync.RWMutex
	fileHandle *os.File
	location   *time.Location
	logChannel chan Entry
	wg         sync.WaitGroup
	closed     bool
	closeChan  chan struct{}
}

// Option is a functional option for configuring the logger
type Option func(*goyujinLogger)

// WithConfig sets a custom configuration
func WithConfig(config *Config) Option {
	return func(l *goyujinLogger) {
		l.config = config
	}
}

// WithLogDir sets the log directory
func WithLogDir(dir string) Option {
	return func(l *goyujinLogger) {
		l.config.LogDir = dir
	}
}

// WithRotation sets the log rotation duration
func WithRotation(duration time.Duration) Option {
	return func(l *goyujinLogger) {
		l.config.LogFileLifetime = duration
	}
}

// WithMaxSize sets the maximum log file size
func WithMaxSize(size int64) Option {
	return func(l *goyujinLogger) {
		l.config.MaxLogSize = size
	}
}

// WithTimeZone sets the timezone for timestamps
func WithTimeZone(tz string) Option {
	return func(l *goyujinLogger) {
		l.config.TimeZone = tz
	}
}

// WithAsync enables asynchronous logging
func WithAsync(bufferSize int) Option {
	return func(l *goyujinLogger) {
		l.config.AsyncWrite = true
		l.config.BufferSize = bufferSize
	}
}

// WithCompression enables log compression for rotated files
func WithCompression() Option {
	return func(l *goyujinLogger) {
		l.config.EnableCompression = true
	}
}

// New creates a new Goyujin logger with the given options
func New(opts ...Option) (Logger, error) {
	logger := &goyujinLogger{
		config:    DefaultConfig(),
		closeChan: make(chan struct{}),
	}

	// Apply options
	for _, opt := range opts {
		opt(logger)
	}

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logger.config.LogDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Load timezone
	loc, err := time.LoadLocation(logger.config.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	logger.location = loc

	// Initialize async logging if enabled
	if logger.config.AsyncWrite {
		logger.logChannel = make(chan Entry, logger.config.BufferSize)
		logger.wg.Add(1)
		go logger.asyncWriter()
	}

	// Start cleanup routine
	go logger.cleanupOldLogs()

	return logger, nil
}

// Log writes a log entry
func (l *goyujinLogger) Log(ctx context.Context, entry Entry) error {
	if l.closed {
		return ErrLoggerClosed
	}

	// Set timestamp if not provided
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().In(l.location)
	}

	// Extract trace ID from context if available
	if traceID := ctx.Value("trace_id"); traceID != nil {
		if tid, ok := traceID.(string); ok {
			entry.TraceID = tid
		}
	}

	// Async or sync write
	if l.config.AsyncWrite {
		select {
		case l.logChannel <- entry:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
			return ErrBufferFull
		}
	}

	return l.writeEntry(entry)
}

// LogWithOptions provides a simpler logging interface
func (l *goyujinLogger) LogWithOptions(ctx context.Context, opts LogOptions) error {
	entry := Entry{
		UserID:   opts.UserID,
		Action:   opts.Action,
		Response: opts.Response,
	}

	if opts.Error != nil {
		errStr := opts.Error.Error()
		entry.Error = &errStr
	}

	if opts.Data != nil {
		entry.Body = opts.Data
	}

	return l.Log(ctx, entry)
}

// Close closes the logger and flushes any pending logs
func (l *goyujinLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return nil
	}

	l.closed = true
	close(l.closeChan)

	// If async, wait for all logs to be written
	if l.config.AsyncWrite {
		close(l.logChannel)
		l.wg.Wait()
	}

	if l.fileHandle != nil {
		return l.fileHandle.Close()
	}

	return nil
}

// Stats returns statistics about the logger
func (l *goyujinLogger) Stats() Stats {
	l.mu.RLock()
	defer l.mu.RUnlock()

	stats := Stats{
		LogDirectory: l.config.LogDir,
	}

	files, err := os.ReadDir(l.config.LogDir)
	if err != nil {
		return stats
	}

	var totalSize int64
	var oldest, newest time.Time

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".log" {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		stats.TotalFiles++
		totalSize += info.Size()

		modTime := info.ModTime()
		if oldest.IsZero() || modTime.Before(oldest) {
			oldest = modTime
		}
		if newest.IsZero() || modTime.After(newest) {
			newest = modTime
		}
	}

	stats.TotalSizeMB = float64(totalSize) / (1024 * 1024)
	if !oldest.IsZero() {
		stats.OldestLog = &oldest
	}
	if !newest.IsZero() {
		stats.NewestLog = &newest
	}

	return stats
}

// Helper functions

func (l *goyujinLogger) getLogFileName() string {
	now := time.Now().In(l.location)
	return filepath.Join(l.config.LogDir, fmt.Sprintf("%s_%s.log",
		l.config.FilePrefix, now.Format(l.config.DateFormat)))
}

func (l *goyujinLogger) writeEntry(entry Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.rotateLogIfNeeded(); err != nil {
		return fmt.Errorf("failed to rotate log: %w", err)
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal entry: %w", err)
	}

	if _, err := l.fileHandle.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write entry: %w", err)
	}

	return l.fileHandle.Sync()
}

func (l *goyujinLogger) asyncWriter() {
	defer l.wg.Done()

	for entry := range l.logChannel {
		if err := l.writeEntry(entry); err != nil {
			// In production, you might want to handle this differently
			fmt.Fprintf(os.Stderr, "goyujin: failed to write log: %v\n", err)
		}
	}
}

func (l *goyujinLogger) rotateLogIfNeeded() error {
	currentFile := l.getLogFileName()

	// Check if we need to open a new file
	if l.fileHandle == nil || l.fileHandle.Name() != currentFile {
		if l.fileHandle != nil {
			l.fileHandle.Close()
		}

		file, err := os.OpenFile(currentFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		l.fileHandle = file
	}

	// Check file size
	info, err := l.fileHandle.Stat()
	if err != nil {
		return err
	}

	if l.config.MaxLogSize > 0 && info.Size() > l.config.MaxLogSize {
		l.fileHandle.Close()

		// Rename with timestamp
		timestamp := time.Now().Format("150405")
		newName := filepath.Join(l.config.LogDir, fmt.Sprintf("%s_%s_%s.log",
			l.config.FilePrefix, time.Now().Format(l.config.DateFormat), timestamp))
		os.Rename(currentFile, newName)

		// Open new file
		file, err := os.OpenFile(currentFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		l.fileHandle = file
	}

	return nil
}

func (l *goyujinLogger) cleanupOldLogs() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.removeOldFiles()
		case <-l.closeChan:
			return
		}
	}
}

func (l *goyujinLogger) removeOldFiles() {
	files, err := os.ReadDir(l.config.LogDir)
	if err != nil {
		return
	}

	cutoff := time.Now().Add(-l.config.LogFileLifetime)

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".log" {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			filepath := filepath.Join(l.config.LogDir, file.Name())
			os.Remove(filepath)
		}
	}
}

// Utility functions

// DecodeBase64 decodes a base64 encoded string
func DecodeBase64(encoded string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

// MustNew creates a new logger and panics on error
func MustNew(opts ...Option) Logger {
	logger, err := New(opts...)
	if err != nil {
		panic(err)
	}
	return logger
}
