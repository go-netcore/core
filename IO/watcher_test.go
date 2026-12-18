// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

func TestFileWatcherObservesMissingFileAndChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	watcher := core.New[*FileWatcher]()
	if _, err := watcher.Watch(path); err != nil {
		t.Fatalf("Watch(missing file) error = %v", err)
	}
	changes := make(chan bool, 4)
	token, err := watcher.Watch(filepath.Join(t.TempDir(), "other.json"))
	if err != nil {
		t.Fatal(err)
	}
	token.RegisterChangeCallback(func([]any) { changes <- token.HasChange() })
	watcher.Start(10 * time.Millisecond)
	defer watcher.Stop()

	write := func(content string, offset time.Duration) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		modification := time.Now().Add(offset)
		if err := os.Chtimes(path, modification, modification); err != nil {
			t.Fatal(err)
		}
	}

	// Watch the target file separately so a token is available for callbacks.
	target, err := watcher.Watch(path)
	if err != nil {
		t.Fatal(err)
	}
	target.RegisterChangeCallback(func([]any) { changes <- target.HasChange() })
	write(`{"value":"one"}`, time.Second)
	if !waitForWatcherSignal(t, changes) {
		t.Fatal("HasChange() = false after the file was created")
	}
	write(`{"value":"two"}`, 2*time.Second)
	if !waitForWatcherSignal(t, changes) {
		t.Fatal("HasChange() = false after the file changed")
	}
}

func TestFileWatcherStopIsSafeAndRestartable(t *testing.T) {
	watcher := core.New[*FileWatcher]()
	watcher.Start(10 * time.Millisecond)

	var wait sync.WaitGroup
	for index := 0; index < 4; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			watcher.Stop()
		}()
	}
	wait.Wait()
	watcher.Stop()

	watcher.Start(10 * time.Millisecond)
	watcher.Stop()
}

func TestFileWatcherRecoversCallbackPanic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	watcher := core.New[*FileWatcher]()
	token, err := watcher.Watch(path)
	if err != nil {
		t.Fatal(err)
	}
	changes := make(chan bool, 2)
	token.RegisterChangeCallback(func([]any) { panic("callback failure") })
	token.RegisterChangeCallback(func([]any) { changes <- token.HasChange() })
	watcher.Start(10 * time.Millisecond)
	defer watcher.Stop()

	if err := os.WriteFile(path, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	modification := time.Now().Add(time.Second)
	if err := os.Chtimes(path, modification, modification); err != nil {
		t.Fatal(err)
	}
	if !waitForWatcherSignal(t, changes) {
		t.Fatal("callback panic prevented change-token state update")
	}
}

func TestFileWatcherUnwatchRemovesRegistration(t *testing.T) {
	watcher := core.New[*FileWatcher]()
	path := filepath.Join(t.TempDir(), "config.json")
	if _, err := watcher.Watch(path); err != nil {
		t.Fatal(err)
	}
	if !watcher.Unwatch(path) {
		t.Fatal("Unwatch should report an existing registration")
	}
	if watcher.Unwatch(path) {
		t.Fatal("second Unwatch should report that the file is no longer registered")
	}
	watcher._locker.Lock()
	count := len(watcher._table)
	watcher._locker.Unlock()
	if count != 0 {
		t.Fatalf("watched entries = %d, want 0", count)
	}
}

func waitForWatcherSignal(t *testing.T, changes <-chan bool) bool {
	t.Helper()
	select {
	case changed := <-changes:
		return changed
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for file change")
	}
	return false
}
