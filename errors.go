package goyujin

import "errors"

var (
	// ErrLoggerClosed is returned when trying to use a closed logger
	ErrLoggerClosed = errors.New("logger is closed")

	// ErrBufferFull is returned when the async buffer is full
	ErrBufferFull = errors.New("log buffer is full")

	// ErrInvalidConfig is returned when configuration is invalid
	ErrInvalidConfig = errors.New("invalid configuration")
)
