// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package logging

import _ "unsafe"
import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)
import "github.com/go-netcore/core"

// ILogger is a common logging standard interface.
type ILogger interface {
	// IsEnabled can determine whether the specified level of
	// logging has been enabled
	IsEnabled(LogLevel) bool
	// Log output the log of specified level by specified format.
	Log(level LogLevel, format string, args ...any)
	// Information print INFORMATION level logs.
	Information(format string, args ...any)
	// Warning print WARNING level logs.
	Warning(format string, args ...any)
	// Debug print DEBUG level logs.
	Debug(format string, args ...any)
	// Error print ERROR level logs.
	Error(format string, args ...any)
	// LogCore print logs with type information and specify the level and format.
	LogCore(typ core.Type, level LogLevel, format string, args ...any)
}

// LogLevel identifies a logging severity level.
type LogLevel string

func level(level int) LogLevel {
	switch level {
	case 0:
		return DEBUG
	case 1:
		return INFORMATION
	case 2:
		return WARNING
	case 3:
		return ERROR
	}
	return ""
}

const (
	// DEBUG identifies debug-level diagnostics.
	DEBUG LogLevel = "DEBUG"
	// INFORMATION identifies informational messages. Its string value is "INFO".
	INFORMATION LogLevel = "INFO"
	// WARNING identifies warning messages.
	WARNING LogLevel = "WARNING"
	// ERROR identifies error messages.
	ERROR LogLevel = "ERROR"
)

const (
	__DEBUG       = 0
	__INFORMATION = 1
	__WARNING     = 2
	__ERROR       = 3
)

const (
	__level                   = " [%c%s%s%c[0m] "
	__time                    = "2006-01-02 15:04:05"
	__enter                   = "\n"
	constantDefaultBufferSize = 32 * 1024
	constantFormatCacheSize   = 256
)

// Logger is the default log component. Ctor is optional: the first log call
// initializes the logger with safe defaults. Configuration is immutable after
// initialization; the first Ctor, CtorOptions, or log call wins.
type Logger struct {
	_levels      map[LogLevel]bool
	_color       map[LogLevel][]byte
	_enableColor bool
	_writer      io.Writer
	_bufferSize  int
	_pool        sync.Pool
	_once        sync.Once
	_writeLocker sync.Mutex
	_errorLocker sync.Mutex
	_lastError   error

	_formatCache     sync.Map
	_formatCacheMu   sync.Mutex
	_formatCacheSize int
}

// Ctor initializes the logger with production defaults: color output to
// stdout and a 32 KiB formatting buffer.
func (t *Logger) Ctor() {
	t._once.Do(func() {
		t.configure(Options{
			_enableColor: true,
			_writer:      os.Stdout,
			_bufferSize:  constantDefaultBufferSize,
		})
	})
}

// CtorOptions initializes the logger with the supplied options. If Ctor,
// CtorOptions, or a log call has already initialized the logger, this call has
// no effect.
func (t *Logger) CtorOptions(options Options) {
	t._once.Do(func() { t.configure(options) })
}

func (t *Logger) configure(options Options) {
	t._levels = map[LogLevel]bool{
		DEBUG:       options._level < 1,
		INFORMATION: options._level < 2,
		WARNING:     options._level < 3,
		ERROR:       options._level < 4,
	}
	t._color = map[LogLevel][]byte{
		DEBUG:       []byte("[1;40;36m"),
		INFORMATION: []byte("[1;40;32m"),
		WARNING:     []byte("[1;40;33m"),
		ERROR:       []byte("[1;40;31m"),
	}
	t._enableColor = options._enableColor
	t._writer = options._writer
	if t._writer == nil {
		t._writer = os.Stdout
	}
	t._bufferSize = options._bufferSize
	if t._bufferSize <= 0 {
		t._bufferSize = constantDefaultBufferSize
	}
	t._pool = sync.Pool{New: func() any {
		buffer := make([]byte, 0, t._bufferSize)
		return &buffer
	}}
}

func (t *Logger) ensureConfigured() {
	t._once.Do(func() {
		t.configure(Options{
			_enableColor: true,
			_writer:      os.Stdout,
			_bufferSize:  constantDefaultBufferSize,
		})
	})
}

func (t *Logger) isLevelEnabled(level LogLevel) bool {
	t.ensureConfigured()
	enabled, ok := t._levels[level]
	if !ok {
		panic("wrong log level")
	}
	return enabled
}

// IsEnabled represents whether the specified level of logging has been enabled.
// Unknown levels panic, matching Log, LogPrefixedf, and LogRecord.
func (t *Logger) IsEnabled(level LogLevel) bool {
	return t.isLevelEnabled(level)
}

// Log outputs the log of specified level by specified format.
func (t *Logger) Log(level LogLevel, format string, args ...any) {
	if !t.isLevelEnabled(level) {
		return
	}
	if len(args) == 0 && t.isPlainFormat(format) {
		t.write(level, format)
		return
	}
	t.write(level, fmt.Sprintf(format, args...))
}

func (t *Logger) write(level LogLevel, message string) {
	bufferPointer := t._pool.Get().(*[]byte)
	buffer := (*bufferPointer)[:0]
	defer func() {
		*bufferPointer = buffer[:0]
		t._pool.Put(bufferPointer)
	}()

	buffer = t.appendHeader(buffer, level)
	buffer = append(buffer, message...)
	buffer = append(buffer, __enter...)
	t.writeBytes(buffer)
}

func (t *Logger) appendHeader(buffer []byte, level LogLevel) []byte {
	buffer = time.Now().AppendFormat(buffer, __time)
	if color, ok := t._color[level]; ok && t._enableColor {
		buffer = fmt.Appendf(buffer, __level, 0x1b, color, level, 0x1b)
	} else {
		buffer = append(buffer, ' ')
		buffer = append(buffer, '[')
		buffer = append(buffer, level...)
		buffer = append(buffer, ']')
		buffer = append(buffer, ' ')
	}
	return buffer
}

func (t *Logger) writePrefixed(level LogLevel, prefix, format string, args ...any) {
	bufferPointer := t._pool.Get().(*[]byte)
	buffer := (*bufferPointer)[:0]
	defer func() {
		*bufferPointer = buffer[:0]
		t._pool.Put(bufferPointer)
	}()

	buffer = t.appendHeader(buffer, level)
	if prefix != "" {
		buffer = append(buffer, prefix...)
		buffer = append(buffer, " - "...)
	}
	buffer = fmt.Appendf(buffer, format, args...)
	buffer = append(buffer, __enter...)
	t.writeBytes(buffer)
}

func (t *Logger) writePrefixedMessage(level LogLevel, prefix, message string) {
	bufferPointer := t._pool.Get().(*[]byte)
	buffer := (*bufferPointer)[:0]
	defer func() {
		*bufferPointer = buffer[:0]
		t._pool.Put(bufferPointer)
	}()

	buffer = t.appendHeader(buffer, level)
	if prefix != "" {
		buffer = append(buffer, prefix...)
		buffer = append(buffer, " - "...)
	}
	buffer = append(buffer, message...)
	buffer = append(buffer, __enter...)
	t.writeBytes(buffer)
}

func (t *Logger) writeBytes(buffer []byte) {
	t._writeLocker.Lock()
	defer t._writeLocker.Unlock()
	err := writeAll(t._writer, buffer)
	t._errorLocker.Lock()
	t._lastError = err
	t._errorLocker.Unlock()
}

func writeAll(writer io.Writer, buffer []byte) error {
	for len(buffer) > 0 {
		written, err := writer.Write(buffer)
		if written > 0 {
			buffer = buffer[written:]
		}
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// LastError returns the most recent write error, if any.
func (t *Logger) LastError() error {
	t._errorLocker.Lock()
	defer t._errorLocker.Unlock()
	return t._lastError
}

// Information prints INFORMATION level logs.
func (t *Logger) Information(format string, args ...any) {
	t.Log(INFORMATION, format, args...)
}

// Warning prints WARNING level logs.
func (t *Logger) Warning(format string, args ...any) {
	t.Log(WARNING, format, args...)
}

// Debug prints DEBUG level logs.
func (t *Logger) Debug(format string, args ...any) {
	t.Log(DEBUG, format, args...)
}

// Error prints ERROR level logs.
func (t *Logger) Error(format string, args ...any) {
	t.Log(ERROR, format, args...)
}

// LogCore prints logs with type information and specify the level and format.
func (t *Logger) LogCore(typ core.Type, level LogLevel, format string, args ...any) {
	if typ == nil {
		t.Log(level, format, args...)
		return
	}

	t.LogPrefixedf(level, typ.FullName(), format, args...)
}

// LogPrefixedf formats the message once and writes prefix followed by " - "
// before it. An empty prefix omits both the prefix and separator.
func (t *Logger) LogPrefixedf(level LogLevel, prefix, format string, args ...any) {
	if !t.isLevelEnabled(level) {
		return
	}
	if len(args) == 0 && t.isPlainFormat(format) {
		t.writePrefixedMessage(level, prefix, format)
		return
	}
	t.writePrefixed(level, prefix, format, args...)
}

func (t *Logger) isPlainFormat(format string) bool {
	if plain, ok := t._formatCache.Load(format); ok {
		return plain.(bool)
	}

	plain := !strings.Contains(format, "%")
	t._formatCacheMu.Lock()
	if t._formatCacheSize < constantFormatCacheSize {
		if _, loaded := t._formatCache.LoadOrStore(format, plain); !loaded {
			t._formatCacheSize++
		}
	}
	t._formatCacheMu.Unlock()
	return plain
}

// LogRecord writes a preformatted message to the pooled record buffer. It
// copies message before returning, so the caller may reuse the slice.
func (t *Logger) LogRecord(level LogLevel, prefix string, message []byte) {
	if !t.isLevelEnabled(level) {
		return
	}

	bufferPointer := t._pool.Get().(*[]byte)
	buffer := (*bufferPointer)[:0]
	defer func() {
		*bufferPointer = buffer[:0]
		t._pool.Put(bufferPointer)
	}()

	buffer = t.appendHeader(buffer, level)
	if prefix != "" {
		buffer = append(buffer, prefix...)
		buffer = append(buffer, " - "...)
	}
	buffer = append(buffer, message...)
	buffer = append(buffer, __enter...)
	t.writeBytes(buffer)
}

const framework LogLevel = "GO-NETCORE"

var frameworkLogger Logger

//go:linkname __log_framework
func __log_framework(format string, args ...any) {
	frameworkLogger.ensureConfigured()
	frameworkLogger.write(framework, fmt.Sprintf(format, args...))
}
