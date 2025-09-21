package IO

import (
	"crypto/md5"
	"fmt"
	"github.com/go-netcore/core"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type fileInfo struct {
	Path    string
	ModTime time.Time
	Size    int64
	Token   *changeToken
}

// FileWatcher monitors file changes. Use 1 monitoring thread per instance.
//
// This class must call the default constructor Ctor to initialize.
type FileWatcher struct {
	_table   map[string]fileInfo
	_locker  sync.Mutex
	_started atomic.Bool
}

func (t *FileWatcher) Ctor() {
	t._table = make(map[string]fileInfo)
}

// Start the watcher.
func (t *FileWatcher) Start(interval time.Duration) {
	if t._started.Swap(true) {
		return
	}
	ticker := time.NewTicker(interval)
	go func(tr *time.Ticker, w *FileWatcher) {
		for {
			<-tr.C
			w._locker.Lock()
			for _, v := range w._table {
				stat, err := os.Stat(v.Path)
				if err != nil {
					return
				}
				if err != nil {
					return
				}
				if v.ModTime != stat.ModTime() || v.Size != stat.Size() {
					v.Size = stat.Size()
					v.ModTime = stat.ModTime()
					v.Token._change = true
					v.Token._event.Invoke()
				} else {
					v.Token._change = false
				}
			}
			w._locker.Unlock()
		}
	}(ticker, t)
}

// Watch the specified file and returns a core.IChangeToken for changed callback.
func (t *FileWatcher) Watch(file string) (core.IChangeToken, error) {
	t._locker.Lock()
	defer t._locker.Unlock()
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	token := &changeToken{}
	t._table[file] = fileInfo{
		Path:    file,
		ModTime: info.ModTime(),
		Size:    info.Size(),
		Token:   token,
	}
	return token, nil
}

// Deprecated: not use
func (t *FileWatcher) hash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

var __event core.A0

type changeToken struct {
	_change bool
	_event  core.EVENT_A0
}

func (t *changeToken) HasChange() bool {
	return t._change
}

func (t *changeToken) RegisterChangeCallback(c func(states []any), states ...any) {
	t._event = __event.Add(func() {
		c(states)
	})
}
