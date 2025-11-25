package webview

import (
	"fmt"
	"os"

	"github.com/NightSling/JadeAssistant/internal/config"
	"github.com/NightSling/JadeAssistant/internal/state"
	webview "github.com/webview/webview_go"
)

func RunWebview() {
	w := webview.New(true)
	w.SetTitle("Jade Assistant")
	w.SetSize(600, 550, webview.HintFixed)
	w.Bind("saveConfig", func(cfg config.Config) {
		err := cfg.SaveConfig()
		if err != nil {
			fmt.Println("Error saving config:", err)
			os.Stdout.Sync()
			return
		}
		fmt.Println("update-config-save")
		os.Stdout.Sync()
	})
	w.Bind("quit", func() {
		w.Terminate()
	})
	w.SetHtml(state.HtmlContent)

	w.Run()
}
