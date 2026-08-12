package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
)

type PluginConfig struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Args any    `json:"args"`
}
type ConfigJson struct {
	Plugins []PluginConfig `json:"plugins"`
}

func StartPlugin(ctx context.Context, cfg PluginConfig) error {
	return nil
}

func StartPlugins(ctx context.Context, cfg ConfigJson) *sync.WaitGroup {
	wg := sync.WaitGroup{}
	for _, plg := range cfg.Plugins {
		err := StartPlugin(ctx, plg)
		if err == nil {
			wg.Add(1)
		} else {
			fmt.Sprintf("Could not start plugin %s! Error: %s\n", plg.Name, err.Error())
		}
	}
	return &wg
}

func ReadConfig(path string) (*ConfigJson, error) {
	var cfg ConfigJson
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(file, &cfg)
	return &cfg, err
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: core <config_path>")
		return
	}
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting current directory!")
		return
	}
	path := filepath.Join(dir, os.Args[1])
	fmt.Println(path)
	cfg, err := ReadConfig(path)
	if err != nil {
		fmt.Println("Usage: core <config_path> || Config path not found, exiting!")
		fmt.Println(err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	wg := StartPlugins(ctx, *cfg)
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
forLoop:
	for {
		select {
		case <-interrupt:
			cancel()
			fmt.Println("Interrupt detected, calling cancel!")
			break forLoop
		}
	}
	wg.Wait()
	fmt.Println("Plugins done running, exiting")
}
