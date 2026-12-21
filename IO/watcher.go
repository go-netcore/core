// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import (
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

type fileInfo struct {
	Path    string
	ModTime time.Time
	Size    int64
	Exists  bool
	Token   *changeToken
}

// FileWatcher monitors file changes. Use 1 monitoring thread per instance.
//
// This class must call the default constructor Ctor to initialize.
type FileWatcher struct {
	_table    map[string]*fileInfo
	_locker   sync.Mutex
	_started  bool
	_stopping bool
	_stop     chan struct{}
	_done     chan struct{}
	_logger   logging.ILogger
}

// Ctor initializes the watcher's file table and logger. It must be called on a
// zero-value FileWatcher before use.
func (t *FileWatcher) Ctor() {
	t._table = make(map[string]*fileInfo)
	t._logger = core.New[*logging.Logger]()
}

// Start the watcher. A non-positive interval is normalized to one second.
func (t *FileWatcher) Start(interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}

	for {
		t._locker.Lock()
		if t._started {
			t._locker.Unlock()
			return
		}
		if t._stopping {
			done := t._done
			t._locker.Unlock()
			<-done
			continue
		}
		stop := make(chan struct{})
		done := make(chan struct{})
		t._started = true
		t._stop = stop
		t._done = done
		t._locker.Unlock()

		go t.run(interval, stop, done)
		return
	}
}

// Stop terminates the polling goroutine and waits for it to exit.
func (t *FileWatcher) Stop() {
	t._locker.Lock()
	if !t._started {
		if t._stopping {
			done := t._done
			t._locker.Unlock()
			<-done
			return
		}
		t._locker.Unlock()
		return
	}
	stop := t._stop
	done := t._done
	t._started = false
	t._stopping = true
	close(stop)
	t._locker.Unlock()
	<-done
	t._locker.Lock()
	t._stopping = false
	t._stop = nil
	t._done = nil
	t._locker.Unlock()
}

func (t *FileWatcher) run(interval time.Duration, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.poll()
		case <-stop:
			return
		}
	}
}

func (t *FileWatcher) poll() {
	type watchedFile struct {
		path    string
		token   *changeToken
		exists  bool
		modTime time.Time
		size    int64
	}
	type changedFile struct {
		token   *changeToken
		changed bool
	}

	t._locker.Lock()
	files := make([]watchedFile, 0, len(t._table))
	for _, entry := range t._table {
		files = append(files, watchedFile{
			path:    entry.Path,
			token:   entry.Token,
			exists:  entry.Exists,
			modTime: entry.ModTime,
			size:    entry.Size,
		})
	}
	t._locker.Unlock()

	changed := make([]changedFile, 0)
	for _, file := range files {
		stat, err := os.Stat(file.path)
		isChanged := false
		exists := file.exists
		modTime := file.modTime
		size := file.size
		if err != nil {
			if os.IsNotExist(err) {
				isChanged = file.exists
				exists = false
			}
		} else {
			isChanged = !file.exists || file.modTime != stat.ModTime() || file.size != stat.Size()
			exists = true
			modTime = stat.ModTime()
			size = stat.Size()
		}

		t._locker.Lock()
		entry, ok := t._table[file.path]
		if !ok || entry.Token != file.token {
			t._locker.Unlock()
			continue
		}
		entry.Exists = exists
		entry.ModTime = modTime
		entry.Size = size
		t._locker.Unlock()
		changed = append(changed, changedFile{token: entry.Token, changed: isChanged})
	}

	for _, item := range changed {
		item.token.setChanged(item.changed)
		if item.changed {
			item.token.invoke(t._logger)
		}
	}
}

// Watch the specified file and returns a core.IChangeToken for changed callback.
// A missing file is accepted so an optional file that appears later can be observed.
func (t *FileWatcher) Watch(file string) (core.IChangeToken, error) {
	t._locker.Lock()
	defer t._locker.Unlock()
	if existing, ok := t._table[file]; ok {
		return existing.Token, nil
	}

	info, err := os.Stat(file)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	token := &changeToken{}
	entry := &fileInfo{Path: file, Token: token}
	if err == nil {
		entry.Exists = true
		entry.ModTime = info.ModTime()
		entry.Size = info.Size()
	}
	t._table[file] = entry
	return token, nil
}

// Unwatch stops monitoring a file and removes its change token from the table.
// It returns false when the file is not currently watched.
func (t *FileWatcher) Unwatch(file string) bool {
	t._locker.Lock()
	_, ok := t._table[file]
	if ok {
		delete(t._table, file)
	}
	t._locker.Unlock()
	return ok
}

type changeToken struct {
	_change    atomic.Bool
	_locker    sync.RWMutex
	_callbacks []func()
}

func (t *changeToken) HasChange() bool {
	return t._change.Load()
}

func (t *changeToken) setChanged(changed bool) {
	t._change.Store(changed)
}

func (t *changeToken) RegisterChangeCallback(c func(states []any), states ...any) {
	if c == nil {
		return
	}
	t._locker.Lock()
	t._callbacks = append(t._callbacks, func() { c(states) })
	t._locker.Unlock()
}

func (t *changeToken) invoke(logger logging.ILogger) {
	t._locker.RLock()
	callbacks := append([]func(){}, t._callbacks...)
	t._locker.RUnlock()
	for _, callback := range callbacks {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil && logger != nil {
					logger.Error("file change callback panic: %v", recovered)
				}
			}()
			callback()
		}()
	}
}
