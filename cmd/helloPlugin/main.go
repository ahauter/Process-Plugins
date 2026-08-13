package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func runForever(ctx context.Context) {
	t := time.Tick(time.Second)

	for {
		select {
		case <-t:
			fmt.Println("Tick")
		case <-ctx.Done():
			fmt.Println("Plugin done")
			return
		}
	}
}
func main() {
	cancel := make(chan os.Signal, 1)
	signal.Ignore(syscall.SIGINT)
	signal.Notify(cancel, syscall.SIGTERM)
	ctx, can := context.WithCancel(context.Background())

	go runForever(ctx)
	select {
	case <-cancel:
		fmt.Println("Shutdown complete!")
		can()
	}
	return
}
