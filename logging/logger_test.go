package logging

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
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
