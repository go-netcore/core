// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package threading

import (
	"fmt"
	"time"
)

func ExampleThreadQueueLocal_SetQueueCapacity() {
	local := NewThreadQueueLocal(8, time.Hour)
	local.SetQueueCapacity(1024)
	defer local.Close()

	fmt.Println(local.Stats().QueueCapacity)
	// Output: 1024
}
