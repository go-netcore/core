package threading

import (
	"fmt"
	"time"
)

func ExampleNewThread() {
	t := NewThread(func() {
		// do something...
	})

	// start thread
	t.Start(func(err error) {
		// handle error
		fmt.Println(err.Error())
	})
}

func ExampleNewThreadParameterized() {
	t := NewThreadParameterized(func(a ...any) {
		// convert parameter
		str := a[0].(string)
		num := a[1].(int)

		// do something...
		fmt.Println(str, num) // "Billy" "100"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 100)
}

func ExampleNewThreadParameterizedA1() {
	t := NewThreadParameterizedA1(func(str string) {
		// do something...
		fmt.Println(str) // "Billy"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy")
}

func ExampleNewThreadParameterizedA2() {
	t := NewThreadParameterizedA2(func(str string, num int) {
		// do something...
		fmt.Printf("%s, %d", str, num) // "Billy, 100"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 100)
}

func ExampleNewThreadParameterizedA3() {
	t := NewThreadParameterizedA3(func(str string, num int, isB bool) {
		// do something...
		if isB {
			fmt.Printf("%s, %d", str, num) // "Billy, 100"
		}
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 100, true)
}

func ExampleNewThreadParameterizedA4() {
	t := NewThreadParameterizedA4(func(str string, n1, n2, n3 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d", str, n1, n2, n3) // "Billy, 1, 2, 3"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3)
}

func ExampleNewThreadParameterizedA5() {
	t := NewThreadParameterizedA5(func(str string, n1, n2, n3, n4 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d, %d", str, n1, n2, n3, n4) // "Billy, 1, 2, 3, 4"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3, 4)
}

func ExampleNewThreadParameterizedA6() {
	t := NewThreadParameterizedA6(func(str string, n1, n2, n3, n4, n5 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d, %d, %d", str, n1, n2, n3, n4, n5) // "Billy, 1, 2, 3, 4, 5"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3, 4, 5)
}

func ExampleNewThreadParameterizedA7() {
	t := NewThreadParameterizedA7(func(str string, n1, n2, n3, n4, n5, n6 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d, %d, %d, %d", str, n1, n2, n3, n4, n5, n6) // "Billy, 1, 2, 3, 4, 5, 6"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3, 4, 5, 6)
}

func ExampleNewThreadParameterizedA8() {
	t := NewThreadParameterizedA8(func(str string, n1, n2, n3, n4, n5, n6, n7 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d, %d, %d, %d, %d", str, n1, n2, n3, n4, n5, n6, n7) // "Billy, 1, 2, 3, 4, 5, 6, 7"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3, 4, 5, 6, 7)
}

func ExampleNewThreadParameterizedA9() {
	t := NewThreadParameterizedA9(func(str string, n1, n2, n3, n4, n5, n6, n7, n8 int) {
		// do something...
		fmt.Printf("%s, %d, %d, %d, %d, %d, %d, %d, %d", str, n1, n2, n3, n4, n5, n6, n7, n8) // "Billy, 1, 2, 3, 4, 5, 6, 7, 8"
	})

	// start thread with arguments
	t.StartParameterized(func(err error) {
		// handle error
		fmt.Println(err.Error())
	}, "Billy", 1, 2, 3, 4, 5, 6, 7, 8)
}

func ExampleNewThreadQueueLocal() {
	// declare instance
	threadLocal := NewThreadQueueLocal(10<<1024, time.Second*10, time.Second*1800)

	// enqueue work by delegation
	threadLocal.QueueWorkItem(func(a ...any) {
		fmt.Printf("%s, %d", a[0], a[1]) // "p1, 1"
	}, func(err error) {
		fmt.Println(err.Error())
	}, "p1", 1)
}

func ExampleSetWorkPoolMaxThread() {
	// set the maximum number of threads allowed by the thread pool
	SetWorkPoolMaxThread(1<<16 - 1) // 65535
}

func ExampleQueueWorkItem() {
	// enqueue work in global queue
	QueueWorkItem(func(states ...any) {
		fmt.Printf("%s, %d", states[0], states[1]) // "p1, 1"
	}, func(err error) {
		fmt.Println(err.Error())
	}, "p1", 1)
}

func ExampleRunTask() {
	RunTask(func(states ...any) {
		fmt.Println(states[0]) // "p1"
	}, nil, "p1")
}

func ExampleRunTaskA1() {
	RunTaskA1(func(state int) {
		fmt.Println(state) // "100"
	}, nil, 1024)
}

func ExampleRunTaskA2() {
	RunTaskA2(func(t1 string, t2 int) {
		// do something...
	}, nil, "hello", 1024)
}

func ExampleRunTaskA3() {
	RunTaskA3(func(t1 string, t2 int, t3 any) {
		// do something...
	}, nil, "string", 1, []int{2, 3})
}

func ExampleRunTaskA4() {
	RunTaskA4(func(t1 string, t2 int, t3 bool, t4 string) {
		// do something...
	}, nil, "s1", 100, true, "s2")
}

func ExampleRunTaskA5() {
	RunTaskA5(func(t1 string, t2 int, t3 bool, t4 string, t5 []int) {
		// do something...
	}, nil, "s1", 100, true, "s2", []int{1, 2})
}

func ExampleRunTaskA6() {
	RunTaskA6(func(t1 string, t2 int, t3 bool, t4 string, t5 []int, t6 string) {
		// do something...
	}, nil, "s1", 100, true, "s2", []int{1, 2}, "s3")
}
func ExampleRunTaskA7() {
	RunTaskA7(func(t1 string, t2 int, t3 bool, t4 string, t5 []int, t6 string, t7 bool) {
		// do something...
	}, nil, "s1", 100, true, "s2", []int{1, 2}, "s3", false)
}
func ExampleRunTaskA8() {
	RunTaskA8(func(t1 string, t2 int, t3 bool, t4 string, t5 []int, t6 string, t7 bool, t8 int) {
		// do something...
	}, nil, "s1", 100, true, "s2", []int{1, 2}, "s3", false, 200)
}
func ExampleRunTaskA9() {
	RunTaskA9(func(t1 string, t2 int, t3 bool, t4 string, t5 []int, t6 string, t7 bool, t8 int, t9 any) {
		// do something...
	}, nil, "s1", 100, true, "s2", []int{1, 2}, "s3", false, 200, 111)
}
func ExampleRunTaskAny() {
	RunTaskAny(func(a ...any) string {
		return a[0].(string)
	}, nil, "string")
}
func ExampleRunTaskF11() {
	RunTaskF11(func(t1 string) bool {
		return t1 == "str"
	}, nil, "str")
}
func ExampleRunTaskF21() {
	RunTaskF21(func(t1 string, t2 int) string {
		// do something...
		return "ok"
	}, nil, "s1", 1)
}
func ExampleRunTaskF31() {
	RunTaskF31(func(t1 string, t2 int, t3 bool) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true)
}
func ExampleRunTaskF41() {
	RunTaskF41(func(t1 string, t2 int, t3 bool, t4 string) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true, "s2")
}
func ExampleRunTaskF51() {
	RunTaskF51(func(t1 string, t2 int, t3 bool, t4 string, t5 int) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true, "s2", 100)
}
func ExampleRunTaskF61() {
	RunTaskF61(func(t1 string, t2 int, t3 bool, t4 string, t5 int, t6 bool) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true, "s2", 100, true)
}
func ExampleRunTaskF71() {
	RunTaskF71(func(t1 string, t2 int, t3 bool, t4 string, t5 int, t6 bool, t7 string) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true, "s2", 100, true, "s3")
}
func ExampleRunTaskF81() {
	RunTaskF81(func(t1 string, t2 int, t3 bool, t4 string, t5 int, t6 bool, t7 string, t8 int) string {
		// do something...
		return "ok"
	}, nil, "s1", 1, true, "s2", 100, true, "s3", 200)
}
func ExampleTask_ContinueWith() {
	t := NewTask(func(states ...any) {
		// do something...
	}).ContinueWith(func(states ...any) {

	})
	t.Start(nil)
}

func ExampleNewCancellationTokenSource() {
	source := NewCancellationTokenSource()
	source.Cancel()
}

func ExampleCancellationTokenSource_Cancel() {
	source := NewCancellationTokenSource()
	token := source.Token()
	source.Cancel()  // cancel right now
	token.IsCancel() // true
}

func ExampleCancellationToken_Register() {
	source := NewCancellationTokenSource()
	token := source.Token()
	// register cancellation events
	token.Register(func(states []any) {
		fmt.Println("canceled")
	})
}

func ExampleCancellationTokenSource_CancelAfter() {
	source := NewCancellationTokenSource()
	token := source.Token()
	source.CancelAfter(1000)            // cancel after 1000 millisecond
	time.Sleep(time.Millisecond * 1000) // simulate time-consuming operations

	token.IsCancel() // true
}

func ExampleContinueWith() {
	t := RunTaskF11(func(t1 string) bool {
		// do something...
		return true
	}, nil, "ok")
	ContinueWith(t, func(b bool, states ...any) string {
		if b {
			return "ok"
		}
		return "failed"
	})
}
func ExampleWaitAny() {
	w1 := CreateEventWaitHandle(Auto)
	w2 := CreateEventWaitHandle(Auto)
	go func(ww []WaitHandle) {
		//do something...

		// wait continuously until there is a signal
		WaitAny(ww, -1)
		fmt.Println("some semaphore completed")
	}([]WaitHandle{w1, w2})

	// set signal
	w1.Set()
	// output: "some semaphore completed"
}

func ExampleWaitAll() {
	w1 := CreateEventWaitHandle(Auto)
	w2 := CreateEventWaitHandle(Auto)
	go func(ww []WaitHandle) {
		//do something...

		// wait continuously until there is a signal
		WaitAll(ww, -1)
		fmt.Println("all semaphore completed")
	}([]WaitHandle{w1, w2})

	// set #1, not output
	w1.Set()
	// set #2
	w2.Set()
	// output: "completed"
}

func ExampleCreateEventWaitHandle() {
	// create auto reset wait-handle
	w := CreateEventWaitHandle(Auto)
	go func(ww WaitHandle) {
		//do something...

		// wait continuously until there is a signal
		ww.WaitOne(-1)
		fmt.Println("completed")
	}(w)

	// set signal
	w.Set()
	//
	//		// create auto reset wait-handle
	//		w := CreateEventWaitHandle(Auto)
	//
	//		// create auto reset semaphore
	//		w1 := CreateEventWaitHandle(Auto)
	//		// set signal
	//		w1.Set()
	//		// because semaphore automatic reset, still blocking
	//		w1.WaitOne(-1)
	//
	//		// create manual reset semaphore
	//		w2 := CreateEventWaitHandle(Manual)
	//		// set signal
	//		w2.Set()
	//		// because semaphore manual reset, thread continues
	//		w2.WaitOne(-1)
	//
	//		// create goroutine for w1
	//		go func(ww WaitHandle) {
	//		    // keep waiting until there is a signal
	//		    for ww.WaitOne(-1) {
	//		        fmt.Println("received w1 signal")
	//		        time.Sleep(time.Second * 1)
	//		    }
	//		}(w1)
	//
	//		// create goroutine for w2
	//		go func(ww WaitHandle) {
	//		    // keep waiting until there is a signal
	//		    for ww.WaitOne(-1) {
	//		        fmt.Println("received w2 signal")
	//		        time.Sleep(time.Second * 1)
	//		    }
	//		    fmt.Println("received invalid signal, ")
	//		}(w2)
	//
	//		// create goroutine for all wait-handle
	//		go func(ww WaitHandle) {
	//		    // keep waiting until there is a signal
	//		   WaitAny()
	//		        fmt.Println("received w2 signal")
	//		        time.Sleep(time.Second * 1)
	//		    }
	//		    fmt.Println("received invalid signal, ")
	//		}(w1, w2)
	//
	//		// set signal valid
	//		w1.Set()
	//
	//		// set w2 signal invalid
	//		w2.Reset()
}

func ExampleThread_Start() {
	//ok ok
}

type aa chan bool
