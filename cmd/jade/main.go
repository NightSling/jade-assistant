package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/exec"
	"strings"

	webview "github.com/NightSling/JadeAssistant/internal"
	"github.com/NightSling/JadeAssistant/internal/config"
	"github.com/NightSling/JadeAssistant/internal/state"
	"github.com/NightSling/JadeAssistant/internal/tray"
)

func main() {

	// Setup profiler for debugging
	go func() {
		log.Println("Starting pprof server on :6060")
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
		return
	}

	var appState state.AppStateinterface

	appState = state.InitializeState(cfg)

	if len(os.Args) > 1 && os.Args[1] == "--window" {
		webview.RunWebview()
		return
	}

	var cmd *exec.Cmd

	tray.SetupTray(func() {
		fmt.Println("Toggling the window...")
		if !appState.GetForkRunning() {
			cmd = exec.Command(os.Args[0], "--window")
			stdoutPipe, err := cmd.StdoutPipe()
			if err != nil {
				log.Fatal(err)
			}
			err = cmd.Start()
			if err != nil {
				log.Fatal(err)
			}
			childPID := cmd.Process.Pid
			fmt.Println("Forked window with PID:", childPID)
			appState.SetForkRunning(true)
			go func() {
				defer func() {
					appState.SetForkRunning(false)
					cmd = nil
				}()

				buf := make([]byte, 1024)
				for {
					n, err := stdoutPipe.Read(buf)
					if err != nil {
						fmt.Printf("Error reading from pipe: %v\n", err)
						break
					}
					if n > 0 {
						output := string(buf[:n])
						fmt.Print(output)
						if strings.Contains(output, "update-config-save") {
							cfg, err := config.LoadConfig()
							if err != nil {
								fmt.Printf("Error loading config: %v\n", err)
								continue
							}
							appState.SetConfig(cfg)
							fmt.Println("Received update-config-save command")
						}
					}
				}
				cmd.Wait()
				cmd = nil
			}()
		} else {
			cmd.Process.Signal(os.Interrupt)
			appState.SetForkRunning(false)
		}
	})
}
