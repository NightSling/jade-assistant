package audio

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

type ffmpegBackend interface {
	StopProcess()
}

type audioHandler struct {
	active []ffmpegBackend
}

var AudioHandlerInstance *audioHandler = &audioHandler{}

func (a *audioHandler) StartRecording() (*recorder, error) {
	tempFile, err := createTempMP3File()
	if err != nil {
		return nil, err
	}

	r := &recorder{
		outputFile: tempFile,
	}

	a.active = append(a.active, r)

	return r, nil
}

func (a *audioHandler) PlayAudio(inputFile string) (*player, error) {
	p := &player{
		audioFile: inputFile,
	}

	a.active = append(a.active, p)

	return p, nil
}

func (a *audioHandler) StopAll() {
	for _, p := range a.active {
		p.StopProcess()
	}
	a.active = nil
}

type player struct {
	audioFile string
	ffmpegCmd *exec.Cmd
}

func (p *player) StartPlaying() error {
	if p.ffmpegCmd != nil {
		return fmt.Errorf("audio is already playing")
	}
	cmd := exec.Command(
		"ffplay",
		"-nodisp",
		"-autoexit",
		"-loglevel", "quiet",
		p.audioFile,
	)

	// Start asynchronously
	err := cmd.Start()
	if err != nil {
		return err
	}

	go func() {
		err = cmd.Wait()
		if err != nil {
			fmt.Printf("Error waiting for ffplay: %v\n", err)
		}
		p.ffmpegCmd = nil
		p.DisposeFile()
	}()

	p.ffmpegCmd = cmd

	return nil
}

func (p *player) StopPlaying() {
	if p.ffmpegCmd == nil {
		return
	}

	err := p.ffmpegCmd.Process.Kill()
	if err != nil {
		p.ffmpegCmd = nil
		p.DisposeFile()
		return
	}

	p.ffmpegCmd = nil
	p.DisposeFile()
}

func (p *player) DisposeFile() {
	if p.audioFile != "" {
		err := os.Remove(p.audioFile)
		if err != nil {
			return
		}
		p.audioFile = ""
	}
}

func (p *player) StopProcess() {
	p.StopPlaying()
	p.DisposeFile()
}

type recorder struct {
	outputFile      string
	ffmpegCmd       *exec.Cmd
	ffmpegStdinPipe io.WriteCloser
}

func (r *recorder) StartRecording() error {
	if r.ffmpegCmd != nil {
		return fmt.Errorf("recording is already in progress")
	}

	cmd := exec.Command(
		"ffmpeg",
		"-f", "pulse", // use "avfoundation" on macOS, "dshow" on Windows
		"-i", "default",
		"-ar", "16000",
		"-ac", "1",
		"-af", "highpass=f=80,lowpass=f=4000,afftdn,dynaudnorm=f=300:g=15,volume=10.0,alimiter=limit=0.98",
		// "-loglevel", "error",
		"-y", r.outputFile,
	)

	cmd.Stdout = os.Stdout

	pipe, err := cmd.StdinPipe()

	if err != nil {
		return fmt.Errorf("Error creating stdin pipe: %v\n", err)
	}

	r.ffmpegStdinPipe = pipe

	// Start asynchronously
	err = cmd.Start()
	if err != nil {
		return err
	}

	r.ffmpegCmd = cmd

	return nil
}

func (r *recorder) Cleanup() {
	r.DisposeFile()
	r.ffmpegCmd = nil
	r.ffmpegStdinPipe = nil
}

func (r *recorder) StopRecording() (string, error) {
	if r.ffmpegCmd == nil {
		return "", fmt.Errorf("ffmpeg command is not running")
	}
	_, err := r.ffmpegStdinPipe.Write([]byte("q\n"))

	if err != nil {
		r.Cleanup()
		return "", fmt.Errorf("Error writing to ffmpeg stdin: %v\n", err)
	}

	// Ignoring error as it means the child has already died.
	_ = waitWithTimeout(r.ffmpegCmd, 5*time.Second)

	return r.outputFile, nil
}

func (r *recorder) DisposeFile() {
	if r.outputFile != "" {
		err := os.Remove(r.outputFile)
		if err != nil {
			return
		}
		r.outputFile = ""
	}
}

func (r *recorder) StopProcess() {
	r.StopRecording()
	r.DisposeFile()
}

func createTempMP3File() (string, error) {
	tempFile, err := os.CreateTemp("", "*.mp3")
	if err != nil {
		return "", err
	}
	defer tempFile.Close()

	return tempFile.Name(), nil
}

func waitWithTimeout(cmd *exec.Cmd, timeout time.Duration) error {
	done := make(chan error, 1)

	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		if err != nil {
			err = cmd.Process.Kill() // kill the process
		}
		return err
	case <-time.After(timeout):
		_ = cmd.Process.Kill() // kill the process
		return fmt.Errorf("timeout: process killed")
	}
}
