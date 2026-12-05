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
