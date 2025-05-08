package main

import (
	"fmt"
	_ "net/http/pprof"
	"os"

	"github.com/NightSling/JadeAssistant/internal/config"
	"github.com/NightSling/JadeAssistant/internal/gui"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
		return
	}
	gui.InitializeWindow(cfg)
}
