// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package logging

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

func newTestLogger(buffer *bytes.Buffer, minimum LogLevel) *Logger {
	options := Options{}
	options.Ctor()
	options.SetColor(false)
	options.SetWriter(buffer)
	options.SetLevel(minimum)
	logger := &Logger{}
	logger.CtorOptions(options)
	return logger
}

func TestLoggersDoNotShareWriters(t *testing.T) {
	var firstBuffer bytes.Buffer
	var secondBuffer bytes.Buffer
	first := newTestLogger(&firstBuffer, DEBUG)
	second := newTestLogger(&secondBuffer, DEBUG)
	first.Information("first")
	second.Information("second")
	if !strings.Contains(firstBuffer.String(), "first") || strings.Contains(firstBuffer.String(), "second") {
		t.Fatalf("first logger output = %q", firstBuffer.String())
	}
	if !strings.Contains(secondBuffer.String(), "second") || strings.Contains(secondBuffer.String(), "first") {
		t.Fatalf("second logger output = %q", secondBuffer.String())
	}
}

func TestOptionsWriterRoundTrip(t *testing.T) {
	var buffer bytes.Buffer
	options := Options{}
	options.Ctor()
	options.SetWriter(&buffer)
	if writer := options.Writer(); writer != &buffer {
		t.Fatalf("Writer() = %T, want configured buffer", writer)
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, WARNING)
	logger.Debug("debug")
	logger.Information("info")
	logger.Warning("warning")
	logger.Error("error")
	output := buffer.String()
	if strings.Contains(output, "debug") || strings.Contains(output, "info") {
		t.Fatalf("disabled levels were written: %q", output)
	}
	if !strings.Contains(output, "warning") || !strings.Contains(output, "error") {
		t.Fatalf("enabled levels missing: %q", output)
	}
}

func TestLoggerUnknownLevelPanicsAcrossPublicEntryPoints(t *testing.T) {
	logger := newTestLogger(&bytes.Buffer{}, DEBUG)
	unknown := LogLevel("TRACE")
	tests := []struct {
		name string
		call func()
	}{
		{name: "IsEnabled", call: func() { logger.IsEnabled(unknown) }},
		{name: "Log", call: func() { logger.Log(unknown, "message") }},
		{name: "LogPrefixedf", call: func() { logger.LogPrefixedf(unknown, "service", "message") }},
		{name: "LogRecord", call: func() { logger.LogRecord(unknown, "service", []byte("message")) }},
		{name: "LogCore with nil type", call: func() { logger.LogCore(nil, unknown, "message") }},
		{name: "LogCore with type", call: func() { logger.LogCore(core.TypeOf[logCoreTestType](), unknown, "message") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s did not panic for unknown level", test.name)
				}
			}()
			test.call()
		})
	}
}

type logCoreTestType struct{}

func TestLoggerLogCoreFormatsPrefixAndMessageInOnePass(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, DEBUG)

	logger.LogCore(core.TypeOf[logCoreTestType](), INFORMATION, "progress=100%% value=%d", 7)

	if output := buffer.String(); !strings.Contains(output, "logCoreTestType - progress=100% value=7") {
		t.Fatalf("LogCore output = %q", output)
	}
}

func TestLoggerLogPrefixedfFormatsOnce(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, DEBUG)

	logger.LogPrefixedf(INFORMATION, "service/cache", "hit=%d ratio=100%%", 3)
	logger.LogPrefixedf(INFORMATION, "", "without-prefix")

	output := buffer.String()
	if !strings.Contains(output, "service/cache - hit=3 ratio=100%") {
		t.Fatalf("LogPrefixedf output = %q", output)
	}
	if !strings.Contains(output, "[INFO] without-prefix") || strings.Contains(output, " - without-prefix") {
		t.Fatalf("empty prefix output = %q", output)
	}
}

func TestLoggerLogRecordWritesPreformattedMessage(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, WARNING)

	logger.LogRecord(DEBUG, "service/cache", []byte("filtered"))
	logger.LogRecord(WARNING, "service/cache", []byte("raw=100% fields=already-encoded"))

	output := buffer.String()
	if strings.Contains(output, "filtered") {
		t.Fatalf("disabled LogRecord was written: %q", output)
	}
	if !strings.Contains(output, "service/cache - raw=100% fields=already-encoded") {
		t.Fatalf("LogRecord output = %q", output)
	}
}

func TestLoggerPlainFormatFastPathPreservesFormatting(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, DEBUG)

	logger.Information("plain message")
	logger.Information("percent=100%%")
	formatWithExtraArgument := "extra arguments"
	logger.Log(INFORMATION, formatWithExtraArgument, 1)
	logger.LogPrefixedf(INFORMATION, "service/cache", "plain prefixed")

	output := buffer.String()
	if !strings.Contains(output, "[INFO] plain message") {
		t.Fatalf("plain message missing: %q", output)
	}
	if !strings.Contains(output, "[INFO] percent=100%") || strings.Contains(output, "percent=100%%") {
		t.Fatalf("percent formatting changed: %q", output)
	}
	if !strings.Contains(output, "extra arguments%!(EXTRA int=1)") {
		t.Fatalf("extra argument diagnostics changed: %q", output)
	}
	if !strings.Contains(output, "service/cache - plain prefixed") {
		t.Fatalf("plain prefixed message missing: %q", output)
	}
}

func TestLoggerFormatCacheIsBounded(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, DEBUG)

	for i := 0; i < constantFormatCacheSize*2; i++ {
		logger.Information("dynamic format " + string(rune('a'+i%26)) + string(rune('a'+i/26)))
	}

	logger._formatCacheMu.Lock()
	size := logger._formatCacheSize
	logger._formatCacheMu.Unlock()
	if size > constantFormatCacheSize {
		t.Fatalf("format cache size = %d, want <= %d", size, constantFormatCacheSize)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

type panicWriter struct {
	panicked bool
}

func (w *panicWriter) Write(p []byte) (int, error) {
	if !w.panicked {
		w.panicked = true
		panic("writer panic")
	}
	return len(p), nil
}

func TestLoggerExposesWriteFailure(t *testing.T) {
	options := Options{}
	options.Ctor()
	options.SetColor(false)
	options.SetWriter(failingWriter{})
	logger := &Logger{}
	logger.CtorOptions(options)
	logger.Information("message")
	if err := logger.LastError(); err == nil || err.Error() != "write failed" {
		t.Fatalf("LastError() = %v", err)
	}
}

func TestLoggerWriterPanicReleasesWriteLock(t *testing.T) {
	options := Options{}
	options.Ctor()
	options.SetColor(false)
	options.SetWriter(&panicWriter{})
	logger := &Logger{}
	logger.CtorOptions(options)

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected writer panic")
			}
		}()
		logger.Information("first")
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		logger.Information("second")
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("logger write lock remained held after writer panic")
	}
}

func TestLoggerConcurrentWrites(t *testing.T) {
	var buffer bytes.Buffer
	logger := newTestLogger(&buffer, DEBUG)
	var waiters sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			for i := 0; i < 50; i++ {
				logger.Information("message")
			}
		}()
	}
	waiters.Wait()
	if count := strings.Count(buffer.String(), "message"); count != 400 {
		t.Fatalf("expected 400 log records, got %d", count)
	}
}

func TestLoggerConfigurationIsImmutableAfterFirstUse(t *testing.T) {
	var first bytes.Buffer
	var second bytes.Buffer
	logger := newTestLogger(&first, DEBUG)

	options := Options{}
	options.Ctor()
	options.SetColor(false)
	options.SetWriter(&second)
	logger.CtorOptions(options)
	logger.Information("message")

	if !strings.Contains(first.String(), "message") {
		t.Fatalf("first writer did not receive the log: %q", first.String())
	}
	if strings.Contains(second.String(), "message") {
		t.Fatalf("logger accepted runtime reconfiguration: %q", second.String())
	}
}
