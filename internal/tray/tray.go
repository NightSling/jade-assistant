package tray

import (
	"fmt"
	"os"
	"syscall"

	"github.com/NightSling/JadeAssistant/internal/embed"
	"github.com/getlantern/systray"
)

func SetupTray(toggleWindow func()) {
	systray.SetIcon(embed.IconData)
	systray.SetTitle("Jade Beauty")
	systray.SetTooltip("Click to open Jade Assistant Settings.")
	trigger := systray.AddMenuItem("Trigger", "Trigger the assistant")
	settings := systray.AddMenuItem("Settings", "Open settings")
	systray.AddSeparator()

	quit := systray.AddMenuItem("Quit", "Close the assistant")

	go func() {
		for {
			select {
			case <-quit.ClickedCh:
				systray.Quit()
				fmt.Println("Sending SIGTERM to self...")

				p, err := os.FindProcess(os.Getpid())
				if err != nil {
					fmt.Println("Error finding process:", err)
					return
				}

				err = p.Signal(syscall.SIGTERM)
				if err != nil {
					fmt.Println("Error sending signal:", err)
				}
			case <-trigger.ClickedCh:
				fmt.Println("Triggering the assistant...")
				p, err := os.FindProcess(os.Getpid())
				if err != nil {
					return
				}
				err = p.Signal(syscall.SIGUSR1)
			case <-settings.ClickedCh:
				toggleWindow()
			}
		}
	}()

	systray.Run(func() {}, func() {})
}
