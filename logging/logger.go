// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package logging

//***************************************************************************
//*  ILogger
//*
//* Create by 18lii
//*
//* Abstract definition and implementation of simple logger.
//*
//***************************************************************************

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
	__level = " [%c%s%s%c[0m] "
	__time  = "2006-01-02 15:04:05"
	__enter = "\n"
)

var c = 1024
var p = sync.Pool{New: func() any {
	b := make([]byte, 32*1024)
	return &b
}}
var q = make(chan []byte, c)
var s = make(chan struct{})
var w io.Writer = os.Stdout
var o = sync.Once{}

// queue 日志处理队列
func queue() {
	for {
		select {
		case <-s:
			for {
				select {
				case buf := <-q:
					write(buf)
				default:
					return
				}
			}
		case buf := <-q:
			write(buf)
		}
	}
}

func write(b []byte) {
	bp := b[:0]
	defer p.Put(&bp)
	_, _ = w.Write(b)
}

// Logger is default log component, this class must call the default
// constructor Ctor to initialize.
type Logger struct {
	_levels      map[LogLevel]bool
	_color       map[LogLevel][]byte
	_enableColor bool
}

func (t *Logger) Ctor() {
	t._levels = make(map[LogLevel]bool)
	t._levels[DEBUG] = true
	t._levels[INFORMATION] = true
	t._levels[WARNING] = true
	t._levels[ERROR] = true
	t._color = make(map[LogLevel][]byte)
	t._color[DEBUG] = []byte("[1;40;36m")
	t._color[INFORMATION] = []byte("[1;40;32m")
	t._color[WARNING] = []byte("[1;40;33m")
	t._color[ERROR] = []byte("[1;40;31m")
	t._enableColor = true
	o.Do(func() {
		go queue()
	})
}

func (t *Logger) CtorOptions(options Options) {
	t.Ctor()
	t._levels[DEBUG] = options._level < 1
	t._levels[INFORMATION] = options._level < 2
	t._levels[WARNING] = options._level < 3
	t._levels[ERROR] = options._level < 4
	t._enableColor = options._enableColor
}

// IsEnabled represents whether the specified level of
// logging has been enabled
func (t *Logger) IsEnabled(level LogLevel) bool {
	if enabled, ok := t._levels[level]; ok {
		return enabled
	}
	panic("wrong log level")
}

// Log output the log of specified level by specified format.
func (t *Logger) Log(level LogLevel, format string, args ...any) {
	if v, ok := t._levels[level]; ok && v {
		bp := p.Get().(*[]byte)
		buf := (*bp)[:0]

		now := time.Now().Format(__time)
		buf = append(buf, now...)
		if c, o := t._color[level]; o && t._enableColor {
			buf = fmt.Appendf(buf, __level, 0x1b, c, level, 0x1b)
		} else {
			buf = append(buf, ' ')
			buf = append(buf, '[')
			buf = append(buf, level...)
			buf = append(buf, ']')
			buf = append(buf, ' ')
		}
		buf = fmt.Appendf(buf, format, args...)
		buf = append(buf, __enter...)
		select {
		case q <- buf:
		default:
			p.Put(bp)
		}
	}
}

// Information print INFORMATION level logs.
func (t *Logger) Information(format string, args ...any) {
	t.Log(INFORMATION, format, args...)
}

// Warning print WARNING level logs.
func (t *Logger) Warning(format string, args ...any) {
	t.Log(WARNING, format, args...)
}

// Debug print DEBUG level logs.
func (t *Logger) Debug(format string, args ...any) {
	t.Log(DEBUG, format, args...)
}

// Error print ERROR level logs.
func (t *Logger) Error(format string, args ...any) {
	t.Log(ERROR, format, args...)
}

// LogCore print logs with type information and specify the level and format.
func (t *Logger) LogCore(typ core.Type, level LogLevel, format string, args ...any) {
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

//go:linkname __log_framework
func __log_framework(format string, args ...any) {
	bp := p.Get().(*[]byte)
	buf := (*bp)[:0]
	now := time.Now().Format(__time)
	buf = append(buf, now...)
	buf = fmt.Appendf(buf, __level, 0x1b, []byte("[1;40;34m"), framework, 0x1b)
	buf = fmt.Appendf(buf, format, args...)
	buf = append(buf, __enter...)
	select {
	case q <- buf:
	default:
		p.Put(bp)
	}
}
