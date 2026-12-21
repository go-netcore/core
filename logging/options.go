// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package logging

import (
	"io"
	"os"
)

var __log_level = map[LogLevel]int{
	DEBUG:       __DEBUG,
	INFORMATION: __INFORMATION,
	WARNING:     __WARNING,
	ERROR:       __ERROR,
}

// Options configures a Logger instance. It is copied when the Logger is created,
// so different Logger instances do not share writer or buffer state.
type Options struct {
	_level       int
	_enableColor bool
	_writer      io.Writer
	_bufferSize  int
}

// Ctor initializes the options with production defaults: DEBUG level, color
// output enabled, stdout as the writer, and a 32 KiB formatting buffer.
func (t *Options) Ctor() {
	t._level = 0
	t._enableColor = true
	t._writer = os.Stdout
	t._bufferSize = constantDefaultBufferSize
}

// LogLevel represents current log level.
func (t *Options) LogLevel() LogLevel { return level(t._level) }

// IsEnableColor reports whether colorized log output is enabled.
func (t *Options) IsEnableColor() bool { return t._enableColor }

// Writer returns the destination writer configured for this Options value.
func (t *Options) Writer() io.Writer { return t._writer }

// SetLevel sets a level of log output.
func (t *Options) SetLevel(level LogLevel) {
	if v, ok := __log_level[level]; ok {
		t._level = v
	} else {
		panic("invalid log level, can only be 'DEBUG', 'INFORMATION', 'WARNING', 'ERROR'")
	}
}

// SetColor sets whether to allow the console to output color logs.
//
// Default is true.
func (t *Options) SetColor(enable bool) {
	t._enableColor = enable
}

// SetWriter sets a custom writer for this logger configuration.
//
// Default is os.Stdout.
func (t *Options) SetWriter(writer io.Writer) {
	t._writer = writer
}

// SetBufferSize sets the formatting buffer size for this logger configuration.
//
// Default is 32 KiB.
func (t *Options) SetBufferSize(size int) {
	if size > 0 {
		t._bufferSize = size
	}
}
