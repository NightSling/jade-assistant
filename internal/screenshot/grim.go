package screenshot

import (
	"fmt"
	"image"
	"math/rand"
	"os"
	"os/exec"
)

type GrimRect struct {
	Width    int
	Height   int
	X        int
	Y        int
	geometry bool
}

var (
	tempImgFile = fmt.Sprintf("/tmp/screenshot_%d.png", rand.Int63())
)

func (r *GrimRect) captureScreenshotGrim() (*ScreenshotHolder, error) {
	var cmd *exec.Cmd

	if r.geometry {
		cmd = exec.Command("grim", "-c", "-g", r.String(), tempImgFile)
		fmt.Println(cmd.String())
	} else {
		cmd = exec.Command("grim", "-c", tempImgFile)
	}

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to capture screenshot with grim: %v", err)
	}

	file, err := os.Open(tempImgFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open captured screenshot: %v", err)
	}
	defer file.Close()
	defer os.Remove(tempImgFile)

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode screenshot: %v", err)
	}

	// Return the decoded image
	return &ScreenshotHolder{
		Image: img,
	}, nil

}

func newGrimRect(width, height, x, y uint16) *GrimRect {
	return &GrimRect{
		Width:    int(width),
		Height:   int(height),
		X:        int(x),
		Y:        int(y),
		geometry: true,
	}
}

// NewGrimRectLegacy is a constructor for GrimRect that doesn't require geometry support.
// It is meant to be used for generic Wayland compositors and compositors that don't support geometry extraction.
func newGrimRectLegacy() *GrimRect {
	return &GrimRect{
		geometry: false,
	}
}

func (r *GrimRect) String() string {
	return fmt.Sprintf("%d,%d %dx%d", r.X, r.Y, r.Width, r.Height)
}
