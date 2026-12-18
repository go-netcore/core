// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	// Position returns the property controlling the current byte offset from
	// the beginning of the stream.
	Position() core.Property[int64]
	// Len returns the property controlling the total length of the stream.
	Len() core.Property[int64]
	// Writeable reports whether the stream supports write operations.
	Writeable() bool
	// Seekable reports whether the stream supports seeking.
	Seekable() bool
	// Readable reports whether the stream supports read operations.
	Readable() bool
	// CanTimeout reports whether the stream supports read and write timeouts.
	CanTimeout() bool
	// ReadTimeout returns the property controlling the read timeout.
	ReadTimeout() core.Property[time.Duration]
	// WriteTimeout returns the property controlling the write timeout.
	WriteTimeout() core.Property[time.Duration]
	// Read reads up to len(p) bytes from the stream into p and returns the
	// number of bytes read and any error encountered.
	Read(p []byte) (int, error)
	// ReadByte reads and returns the next byte from the stream.
	ReadByte() (byte, error)
	// ReadAt reads bytes from the stream starting at off into p and returns the
	// number of bytes read and any error encountered.
	ReadAt(p []byte, off int64) (n int, err error)
	// ReadAsync asynchronously reads from the stream into the supplied buffer.
	// The cancellation token may be nil.
	ReadAsync([]byte, *threading.CancellationToken) threading.TaskAny[error]
	// ReadSectionAsync asynchronously reads count bytes at offset into buff.
	// The cancellation token may be nil.
	ReadSectionAsync(buff []byte, offset, count int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// Write writes len(p) bytes from p to the stream and returns the number of
	// bytes written and any error encountered.
	Write(p []byte) (int, error)
	// WriteByte writes a single byte to the stream.
	WriteByte(p byte) error
	// WriteAt writes len(p) bytes from p at offset off and returns the number of
	// bytes written and any error encountered.
	WriteAt(p []byte, off int64) (int, error)
	// WriteAsync asynchronously writes p to the stream. The cancellation token
	// may be nil.
	WriteAsync(p []byte, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// WriteSectionAsync asynchronously writes count bytes from p using offset.
	// The cancellation token may be nil.
	WriteSectionAsync(p []byte, offset, count int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// Flush clears any buffers associated with the stream.
	Flush() error
	// FlushAsync asynchronously clears any buffers associated with the stream.
	// The cancellation token may be nil.
	FlushAsync(cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// CopyTo copies the remaining bytes from the stream to writer and returns
	// the number of bytes copied.
	CopyTo(writer io.Writer) (int64, error)
	// CopyToAsync asynchronously copies up to n bytes to writer. A negative n
	// copies the remaining stream. The cancellation token may be nil.
	CopyToAsync(writer io.Writer, n int64, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// Seek sets the stream position relative to origin and returns the new
	// position.
	Seek(offset int64, origin int) (int64, error)
	// Peek returns up to n bytes from the current read position without
	// advancing the position.
	Peek(n int) ([]byte, error)
	// Close releases the resources held by the stream.
	Close() error
	// CloseAsync asynchronously releases the resources held by the stream.
	CloseAsync() threading.TaskAny[error]
}

// StreamBase is base class for byte stream, only for inheritance purposes,
// enable users to easily implement the Stream interface;
//
// All methods in this category have not been implemented, Please do not
// directly instantiated this type.
type StreamBase struct{}

// Readable reports whether the stream supports reading. StreamBase returns
// false; derived types should override it when reading is supported.
func (t *StreamBase) Readable() bool {
	return false
}

// Writeable reports whether the stream supports writing. StreamBase returns
// false; derived types should override it when writing is supported.
func (t *StreamBase) Writeable() bool {
	return false
}

// Seekable reports whether the stream supports seeking. StreamBase returns
// false; derived types should override it when seeking is supported.
func (t *StreamBase) Seekable() bool {
	return false
}

// CanTimeout reports whether the stream supports timeouts. StreamBase returns
// false; derived types should override it when timeouts are supported.
func (t *StreamBase) CanTimeout() bool {
	return false
}

// ReadTimeout returns the property used to get or set the read timeout.
// StreamBase returns zero and panics when the value is assigned.
func (t *StreamBase) ReadTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		return 0
	}, func(i time.Duration) {
		panic("not implemented")
	})
}

// CopyTo copies the stream to writer using io.Copy and returns the number of
// bytes copied.
func (t *StreamBase) CopyTo(writer io.Writer) (int64, error) {
	return io.Copy(writer, t)
}

// CopyToAsync asynchronously copies up to n bytes to writer. A negative n
// copies the remaining stream, and an EOF caused by reaching n bytes is not
// reported as an error. A nil writer returns a failed task.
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

// Close releases the resources held by the stream. StreamBase returns a
// not-implemented error.
func (t *StreamBase) Close() error {
	return errors.New("not implemented")
}

// Read reads bytes from the stream into p. StreamBase returns a not-implemented
// error.
func (t *StreamBase) Read([]byte) (int, error) {
	return 0, errors.New("not implemented")
}

// ReadAt reads bytes from the stream starting at offset into p. StreamBase
// returns a not-implemented error.
func (t *StreamBase) ReadAt([]byte, int64) (int, error) {
	return 0, errors.New("not implemented")
}

// ReadByte reads the next byte from the stream. StreamBase returns a
// not-implemented error.
func (t *StreamBase) ReadByte() (byte, error) {
	return 0, errors.New("not implemented")
}

// ReadAsync asynchronously reads from the stream into the supplied buffer.
// StreamBase returns a failed task with a not-implemented error.
func (t *StreamBase) ReadAsync([]byte, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}

// ReadSectionAsync asynchronously reads a section of the stream into the
// supplied buffer. StreamBase returns a failed task with a not-implemented
// error.
func (t *StreamBase) ReadSectionAsync([]byte, int64, int64, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}

// Flush clears any buffers associated with the stream. StreamBase returns a
// not-implemented error.
func (t *StreamBase) Flush() error { return errors.New("not implemented") }

// FlushAsync asynchronously clears any buffers associated with the stream.
// StreamBase returns a failed task with a not-implemented error.
func (t *StreamBase) FlushAsync(*threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}

// Position returns the property used to get or set the current stream
// position. StreamBase returns zero and panics when the value is assigned.
func (t *StreamBase) Position() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return 0
	}, func(i int64) {
		panic("not implemented")
	})
}

// Len returns the property used to get or set the stream length. StreamBase
// returns zero and panics when the value is assigned.
func (t *StreamBase) Len() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return 0
	}, func(i int64) {
		panic("not implemented")
	})
}

// WriteTimeout returns the property used to get or set the write timeout.
// StreamBase returns zero and panics when the value is assigned.
func (t *StreamBase) WriteTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		return 0
	}, func(i time.Duration) {
		panic("not implemented")
	})
}

// Write writes p to the stream. StreamBase returns a not-implemented error.
func (t *StreamBase) Write(p []byte) (int, error) {
	return 0, errors.New("not implemented")
}

// WriteByte writes a single byte to the stream. StreamBase returns a
// not-implemented error.
func (t *StreamBase) WriteByte(p byte) error {
	return errors.New("not implemented")
}

// WriteAt writes p to the stream at offset. StreamBase returns a
// not-implemented error.
func (t *StreamBase) WriteAt([]byte, int64) (int, error) {
	return 0, errors.New("not implemented")
}

// WriteAsync asynchronously writes p to the stream. StreamBase returns a failed
// task with a not-implemented error.
func (t *StreamBase) WriteAsync([]byte, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}

// WriteSectionAsync asynchronously writes a section of p to the stream.
// StreamBase returns a failed task with a not-implemented error.
func (t *StreamBase) WriteSectionAsync([]byte, int64, int64, *threading.CancellationToken) threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}

// Seek sets the stream position relative to origin and returns the new
// position. StreamBase returns a not-implemented error.
func (t *StreamBase) Seek(int64, int) (int64, error) {
	return 0, errors.New("not implemented")
}

// Peek returns bytes from the current read position without advancing it.
// StreamBase returns a not-implemented error.
func (t *StreamBase) Peek(n int) ([]byte, error) {
	return nil, errors.New("not implemented")
}

// CloseAsync asynchronously releases the resources held by the stream.
// StreamBase returns a failed task with a not-implemented error.
func (t *StreamBase) CloseAsync() threading.TaskAny[error] {
	return threading.FromResult(errors.New("not implemented"))
}
