package main

import (
	"fmt"
	"time"

	"github.com/NightSling/JadeAssistant/internal/audio"
)

func main() {
	recorder, err := audio.AudioHandlerInstance.StartRecording()
	// defer recorder.DisposeFile()
	if err != nil {
		fmt.Printf("Error starting recording: %v\n", err)
		return
	}

	// record for 10 seconds
	err = recorder.StartRecording()
	if err != nil {
		fmt.Printf("Error starting recording: %v\n", err)
	}
	// Wait for 10 seconds
	time.Sleep(10 * time.Second)
	// Stop the recording
	path, err := recorder.StopRecording()

	if err != nil {
		fmt.Printf("Error stopping recording: %v\n", err)
		return
	}

	fmt.Println("Recording saved to:", path)
	time.Sleep(1 * time.Second)

	player, err := audio.AudioHandlerInstance.PlayAudio(path)
	if err != nil {
		fmt.Printf("Error playing audio: %v\n", err)
		return
	}

	err = player.StartPlaying()
	time.Sleep(10 * time.Second)

	player.StopProcess()
	recorder.StopProcess()

	return
}
