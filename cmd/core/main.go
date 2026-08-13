package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
)

type PluginConfig struct {
	Name string        `json:"name"`
	Path string        `json:"path"`
	Args []interface{} `json:"args"`
}
type ConfigJson struct {
	Plugins []PluginConfig `json:"plugins"`
}

func PipeOut(name, prefix string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fmt.Printf("%s | %s -> %s\n", name, prefix, scanner.Text())
	}
}

func StartPlugin(ctx context.Context, wg *sync.WaitGroup, cfg PluginConfig) error {
	dir, _ := os.Getwd()
	cmd := filepath.Join(dir, cfg.Path)
	proc := exec.Command(cmd)
	stdOut, err := proc.StdoutPipe()
	stderr, err := proc.StderrPipe()
	if err != nil {
		fmt.Println("Could not connect to process std out / std err")
		fmt.Println(err.Error())
	} else {
		go PipeOut(cfg.Name, "STD OUT", stdOut)
		go PipeOut(cfg.Name, "STD ERR", stderr)
	}
	err = proc.Start()
	if err != nil {
		return err
	}
	wg.Add(1)
	done := make(chan error, 1)

	go func() {
		done <- proc.Wait()
	}()

	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			err := proc.Process.Signal(syscall.SIGTERM)
			if err != nil {
				fmt.Printf("Error sending signal to process! Error %s\n", err.Error())
				fmt.Println("Attempting to kill process!")
				err = proc.Process.Kill()
				if err != nil {
					fmt.Printf("Error killing process! Error %s\n", err.Error())
				}
			}
			if err = <-done; err != nil {
				fmt.Println("Process exited:", err)
			}
		case err := <-done:
			if err != nil {
				fmt.Printf("Error killing process! Error %s\n", err.Error())
			} else {
				fmt.Println("Process exited successfully, exiting")
			}
		}
	}()
	return nil
}

func StartPlugins(ctx context.Context, cfg ConfigJson) *sync.WaitGroup {
	wg := sync.WaitGroup{}
	for _, plg := range cfg.Plugins {
		err := StartPlugin(ctx, &wg, plg)
		if err != nil {
			fmt.Printf("Could not start plugin %s! Error: %s\n", plg.Name, err.Error())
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
			fmt.Println("\nInterrupt detected, calling cancel!")
			break forLoop
		}
	}
	wg.Wait()
	fmt.Println("Plugins done running, exiting")
}
