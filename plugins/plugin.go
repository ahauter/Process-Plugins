package plugins

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func RunPlugin(pluginFunc func(context.Context)) {
	fmt.Println("Called from the run plugin function")
	cancel := make(chan os.Signal, 1)
	signal.Ignore(syscall.SIGINT)
	signal.Notify(cancel, syscall.SIGTERM)
	ctx, can := context.WithCancel(context.Background())

	go pluginFunc(ctx)
	select {
	case <-cancel:
		fmt.Println("Shutdown complete!")
		can()
	}
	return
}
