// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package logging

import "io"

var __log_level = map[LogLevel]int{
	DEBUG:       __DEBUG,
	INFORMATION: __INFORMATION,
	WARNING:     __WARNING,
	ERROR:       __ERROR,
}

// Options for the Logger. This class must call the default
// constructor Ctor to initialize.
type Options struct {
	_level       int
	_enableColor bool
}

func (t *Options) Ctor() {
	t._level = 0
	t._enableColor = true
}

// LogLevel represents current log level.
func (t *Options) LogLevel() LogLevel { return level(t._level) }

func (t *Options) IsEnableColor() bool { return t._enableColor }

// SetLevel sets a level of log output.
func (t *Options) SetLevel(level LogLevel) {
	if v, ok := __log_level[level]; ok {
		t._level = v
	} else {
		panic("invalid log level, can only be 'DEBUG', 'INFORMATION', 'WARNING', 'ERROR'")
	}
}

// SetColor set whether to allow the console to output color logs.
//
// Default is true.
func (t *Options) SetColor(enable bool) {
	t._enableColor = enable
}

// SetWriter set custom writer for the log.
//
// Default is os.Stdout.
func (t *Options) SetWriter(writer io.Writer) {
	w = writer
}

// SetBufferSize set the buffer size for the log.
//
// Default is 1024.
func (t *Options) SetBufferSize(size int) {
	c = size
}
