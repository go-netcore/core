// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

// IChangeToken is an abstraction used to notify some changes.
type IChangeToken interface {
	HasChange() bool
	// RegisterChangeCallback register callbacks for changes.
	RegisterChangeCallback(func(states []any), ...any)
}
