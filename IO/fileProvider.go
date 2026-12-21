// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import "github.com/go-netcore/core"

// IFileProvider supplies file information and change notifications.
type IFileProvider interface {
	// GetFileInfo returns the file information exposed by the provider.
	GetFileInfo() (IFileInfo, error)
	// Watch returns a change token that notifies subscribers when the provider
	// contents change.
	Watch() core.IChangeToken
}
