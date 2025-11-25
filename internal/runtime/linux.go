package runtime

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/NightSling/JadeAssistant/internal/state"
)

func Suspend(state state.AppStateinterface) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGINT)

	fmt.Println("Application running. Waiting for signals...")

	for {
		sig := <-sigCh
		fmt.Printf("Received signal: %v\n", sig)

		switch sig {
		case syscall.SIGUSR1:
			fmt.Println("Handling SIGUSR1...")
		case syscall.SIGTERM, syscall.SIGINT:
			fmt.Println("Shutting down...")
			return
		}
	}
}
