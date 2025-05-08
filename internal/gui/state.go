package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/NightSling/JadeAssistant/internal/config"
	"github.com/NightSling/JadeAssistant/internal/tray"
)

type appstate struct {
	config *config.Config
	a      fyne.App
	w      fyne.Window
}

func InitializeWindow(cfg *config.Config) *appstate {
	state := &appstate{
		config: cfg,
		a:      app.NewWithID("com.daysling.jadeassistant"),
	}
	state.w = state.a.NewWindow("Jade Assistant")

	state.w.Resize(fyne.NewSize(600, 500))
	state.w.SetFixedSize(true)
	if desk, ok := state.a.(desktop.App); ok {
		tray.SetupTray(desk, func() {
			ToggleWindow(state)
		})
	}
	state.w.Hide()

	inputApiKey := widget.NewEntry()
	inputApiKey.SetPlaceHolder("Gemini API Key")
	inputApiKey.Password = true
	inputApiKey.Text = state.config.GeminiAPIKey

	textAreaTranscriber := widget.NewMultiLineEntry()
	textAreaTranscriber.SetPlaceHolder("Transcriber System Prompt")
	textAreaTranscriber.Text = state.config.TranscriberSystemPrompt
	textAreaTranscriber.Wrapping = fyne.TextWrapBreak
	textAreaTranscriber.SetMinRowsVisible(10)

	textAreaAssistant := widget.NewMultiLineEntry()
	textAreaAssistant.SetPlaceHolder("Assistant System Prompt")
	textAreaAssistant.Text = state.config.AssistantSystemPrompt
	textAreaAssistant.Wrapping = fyne.TextWrapBreak
	textAreaAssistant.SetMinRowsVisible(10)

	form := widget.NewForm(
		widget.NewFormItem("Gemini API Key", inputApiKey),
		widget.NewFormItem("Transcriber System Prompt", textAreaTranscriber),
		widget.NewFormItem("Assistant System Prompt", textAreaAssistant),
		widget.NewFormItem("", widget.NewButton("Save", func() {
			state.config.TranscriberSystemPrompt = textAreaTranscriber.Text
			state.config.AssistantSystemPrompt = textAreaAssistant.Text
			state.config.GeminiAPIKey = inputApiKey.Text
			state.config.SaveConfig()
		})),
	)
	form.Orientation = widget.Vertical

	paddedCntr := container.NewPadded(form)
	paddedCntr.Layout = layout.NewCustomPaddedLayout(15, 15, 15, 15)

	scrollContainerA := container.NewVScroll(paddedCntr)
	scrollContainerA.SetMinSize(fyne.NewSize(600, 500))

	state.w.SetContent(scrollContainerA)
	state.w.SetCloseIntercept(func() {
		state.w.Hide()
	})
	state.a.Run()
	return state
}

var isWindowOpen bool = false

func ToggleWindow(state *appstate) {
	if isWindowOpen {
		state.w.Hide()
		isWindowOpen = false
		return
	}
	state.w.Show()
	isWindowOpen = true
}
