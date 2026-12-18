// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package IO

import (
	"bytes"
	"testing"
)

type readOnlyTestStream struct {
	StreamBase
	reader *bytes.Buffer
}

func (t *readOnlyTestStream) Read(p []byte) (int, error) {
	return t.reader.Read(p)
}

func TestCopyToAsyncRejectsNilWriter(t *testing.T) {
	stream := &readOnlyTestStream{reader: bytes.NewBufferString("abc")}
	task := stream.CopyToAsync(nil, -1, nil)
	errorValue := task.Result()
	if errorValue == nil || errorValue.Error() != "writer cannot be nil" {
		t.Fatalf("expected nil writer error, got %v", errorValue)
	}
}
