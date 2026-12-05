// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package logging

import _ "unsafe"
import (
	"fmt"
	"io"
	"os"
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
	DEBUG       LogLevel = "DEBUG"
	INFORMATION LogLevel = "INFO"
	WARNING     LogLevel = "WARNING"
	ERROR       LogLevel = "ERROR"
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
}

func (t *Logger) Ctor() {
	t._once.Do(func() {
		t.configure(Options{
			_enableColor: true,
			_writer:      os.Stdout,
			_bufferSize:  constantDefaultBufferSize,
		})
	})
}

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

// IsEnabled represents whether the specified level of logging has been enabled.
func (t *Logger) IsEnabled(level LogLevel) bool {
	t.ensureConfigured()
	if enabled, ok := t._levels[level]; ok {
		return enabled
	}
	panic("wrong log level")
}

// Log outputs the log of specified level by specified format.
func (t *Logger) Log(level LogLevel, format string, args ...any) {
	t.ensureConfigured()
	if enabled, ok := t._levels[level]; !ok || !enabled {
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

	buffer = append(buffer, time.Now().Format(__time)...)
	if color, ok := t._color[level]; ok && t._enableColor {
		buffer = fmt.Appendf(buffer, __level, 0x1b, color, level, 0x1b)
	} else {
		buffer = append(buffer, ' ')
		buffer = append(buffer, '[')
		buffer = append(buffer, level...)
		buffer = append(buffer, ']')
		buffer = append(buffer, ' ')
	}
	buffer = append(buffer, message...)
	buffer = append(buffer, __enter...)
	t.writeBytes(buffer)
}

func (t *Logger) writeBytes(buffer []byte) {
	t._writeLocker.Lock()
	err := writeAll(t._writer, buffer)
	t._writeLocker.Unlock()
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
	t.Log(level, "%s - %s", typ.FullName(), fmt.Sprintf(format, args...))
}

func (t *Logger) appendInt(buf []byte, num, width int) []byte {
	var b [20]byte
	i := len(b)
	for num >= 10 || width > 1 {
		width--
		i--
		b[i] = byte(num%10) + '0'
		num /= 10
	}
	i--
	b[i] = byte(num) + '0'
	return append(buf, b[i:]...)
}

const framework LogLevel = "GO-NETCORE"

var frameworkLogger Logger

//go:linkname __log_framework
func __log_framework(format string, args ...any) {
	frameworkLogger.ensureConfigured()
	frameworkLogger.write(framework, fmt.Sprintf(format, args...))
}
