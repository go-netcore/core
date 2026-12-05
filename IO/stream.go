// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package IO

//***************************************************************************
//* Definition of byte stream operation standard
//*
//* Create by 18lii 2025-3-6
//*
//* 1. Definition of byte stream operation standard interface.
//* 2. Definition of byte stream operation standard base class.
//*
//***************************************************************************

import (
	"errors"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
	"io"
	"time"
)

// Stream is integration interface for I/O operation.
type Stream interface {
	Position() core.Property[int64]
	Len() core.Property[int64]
	Writeable() bool
	Seekable() bool
	Readable() bool
	CanTimeout() bool
	ReadTimeout() core.Property[time.Duration]
	WriteTimeout() core.Property[time.Duration]
	Read(p []byte) (int, error)
	ReadByte() (byte, error)
	ReadAt(p []byte, off int64) (n int, err error)
	ReadAsync([]byte, *threading.CancellationToken) threading.TaskAny[error]
	ReadSectionAsync(buff []byte, offset, count int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	Write(p []byte) (int, error)
	WriteByte(p byte) error
	WriteAt(p []byte, off int64) (int, error)
	WriteAsync(p []byte, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	WriteSectionAsync(p []byte, offset, count int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	Flush() error
	FlushAsync(cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	CopyTo(writer io.Writer) (int64, error)
	CopyToAsync(writer io.Writer, n int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	Seek(offset int64, origin int) (int64, error)
	Peek(n int) ([]byte, error)
	Close() error
	CloseAsync() threading.TaskAny[error]
}

// StreamBase is base class for byte stream, only for inheritance purposes,
// enable users to easily implement the Stream interface;
//
// All methods in this category have not been implemented, Please do not
// directly instantiated this type.
type StreamBase struct{}

func (t *StreamBase) Readable() bool {
	return false
}
func (t *StreamBase) Writeable() bool {
	return false
}
func (t *StreamBase) Seekable() bool {
	return false
}
func (t *StreamBase) CanTimeout() bool {
	return false
}
func (t *StreamBase) ReadTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		return 0
	}, func(i time.Duration) {
		panic("not implemented")
	})
}
func (t *StreamBase) CopyTo(writer io.Writer) (int64, error) {
	return io.Copy(writer, t)
}
func (t *StreamBase) CopyToAsync(writer io.Writer, n int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error] {
	if writer == nil {
		return threading.FromResult(errors.New("writer cannot be nil"))
	}
	return threading.RunTaskF21(func(w io.Writer, count int64) error {
		var err error
		if count < 0 {
			_, err = io.Copy(w, t)
		} else {
			_, err = io.CopyN(w, t, count)
			if errors.Is(err, io.EOF) {
				err = nil
			}
		}
		return err
	}, cancellationToken, writer, n)
}
func (t *StreamBase) Close() error {
	return errors.New("not implemented")
}
func (t *StreamBase) Read([]byte) (int, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) ReadAt([]byte, int64) (int, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) ReadByte() (byte, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) ReadAsync([]byte, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
func (t *StreamBase) ReadSectionAsync([]byte, int64, int64, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
func (t *StreamBase) Flush() error { return errors.New("not implemented") }

func (t *StreamBase) FlushAsync(*threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
func (t *StreamBase) Position() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return 0
	}, func(i int64) {
		panic("not implemented")
	})
}
func (t *StreamBase) Len() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return 0
	}, func(i int64) {
		panic("not implemented")
	})
}
func (t *StreamBase) WriteTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		return 0
	}, func(i time.Duration) {
		panic("not implemented")
	})
}
func (t *StreamBase) Write(p []byte) (int, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) WriteByte(p byte) error {
	return errors.New("not implemented")
}
func (t *StreamBase) WriteAt([]byte, int64) (int, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) WriteAsync([]byte, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
func (t *StreamBase) WriteSectionAsync([]byte, int64, int64, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
func (t *StreamBase) Seek(int64, int) (int64, error) {
	return 0, errors.New("not implemented")
}
func (t *StreamBase) Peek(n int) ([]byte, error) {
	return nil, errors.New("not implemented")
}
func (t *StreamBase) CloseAsync() threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
