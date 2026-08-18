package main

import (
	"context"
	"fmt"
	"github.com/ahauter/processPlugins/plugins"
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
	plugins.RunPlugin(runForever)
	return
}
