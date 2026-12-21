// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import "os"

// IFileInfo exposes a file handle and its metadata.
type IFileInfo interface {
	// File returns the underlying file handle.
	File() *os.File
	// FileInfo returns the metadata for this file.
	FileInfo() os.FileInfo
}
