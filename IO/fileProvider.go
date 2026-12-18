// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import "github.com/go-netcore/core"

type IFileProvider interface {
	GetFileInfo() (IFileInfo, error)
	Watch() core.IChangeToken
}
