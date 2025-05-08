package tray

import (
	"fmt"
	"os"
	"syscall"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/NightSling/JadeAssistant/internal/embed"
)

func SetupTray(desk desktop.App, toggleWindow func()) {
	menu := readyMenu(toggleWindow)
	desk.SetSystemTrayMenu(menu)
	desk.SetSystemTrayIcon(fyne.NewStaticResource("icon.png", embed.IconData))
}

func readyMenu(toggleWindow func()) *fyne.Menu {
	menu := fyne.NewMenu("Jade Assistant",
		fyne.NewMenuItem("Trigger", func() {
			fmt.Println("Triggering the assistant...")
		}),
		fyne.NewMenuItem("Settings", func() {
			toggleWindow()
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", func() {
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
		}))

	return menu
}
