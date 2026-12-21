// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package IO provides wrapper of I/O stream.
//
// The package defines the abstraction of an I/O stream integration
// interface, and implements the abstract class StreamBase.
//
// All methods of StreamBase are not implemented, inherit and implement
// StreamBase to use it as a universal I/O class for adapting to complex
// requirements.
//
// The IFileInfo and IFileProvider are abstract interfaces that define file
// operation contracts.
//
// The FileWatcher used to watching file changes, only monit size and modify
// time. This class must call the default constructor FileWatcher.Ctor to
// initialize.
//
//	var watcher *FileWatcher = &FileWatcher
//	// start the file scan
//	watcher.Start(time.Second * 5) // scan file interval 5 second
//	// watch specified file
//	watcher.Watch()
//
// # Core Object
//
// Stream,
// StreamBase,
// IFileInfo,
// IFileProvider,
// FileWatcher
package IO

// @ Create by 18lii 2025-3-6
