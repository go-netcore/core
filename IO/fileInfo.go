// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import "os"

type IFileInfo interface {
	File() *os.File
	FileInfo() os.FileInfo
}
