package IO

import (
	"github.com/go-netcore/core/threading"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var monitoring bool

func SignalMonitor[T any](action func(os.Signal, T), token *threading.CancellationToken, delay time.Duration, states ...T) {
	if monitoring {
		return
	}
	monitoring = true
	c := make(chan os.Signal)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL)
	for !token.IsCancel() {
		action(<-c, states[0])
		if delay == 0 {
			delay = time.Second * 5
		}
		time.Sleep(delay)
	}
}
