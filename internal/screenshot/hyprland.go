//go:build linux

package screenshot

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

func captureScreenshotHyprland() (*ScreenshotHolder, error) {
	geom, error := extractFocusedWindowGeometryHyprland()

	if error != nil {
		return nil, error
	}

	if geom == nil {
		return nil, nil
	}

	return geom.captureScreenshotGrim()
}

func extractFocusedWindowGeometryHyprland() (*GrimRect, error) {
	cmd := exec.Command("hyprctl", "activewindow", "-j")

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get active window from hyprctl: %v", err)
	}

	var win struct {
		At struct {
			X uint16 `json:"x"`
			Y uint16 `json:"y"`
		} `json:"at"`
		Size struct {
			X uint16 `json:"x"`
			Y uint16 `json:"y"`
		} `json:"size"`
	}

	err = json.Unmarshal(out, &win)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON from hyprctl: %v", err)
	}

	geom := newGrimRect(win.Size.X, win.Size.Y, win.At.X, win.At.Y)

	return geom, nil
}
