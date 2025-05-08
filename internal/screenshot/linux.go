//go:build linux

package screenshot

import (
	"fmt"
	"os"
)

func CaptureScreenshot() (*ScreenshotHolder, error) {
	// platform-specific implementation for Linux
	if os.Getenv("SWAYSOCK") != "" {
		return captureScreenshotSway()
	} else if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		return captureScreenshotHyprland()
	} else if os.Getenv("WAYLAND_DISPLAY") != "" {
		return captureScreenshotWayland()
	} else {
		fmt.Println("Unsupported or unknown Wayland compositor")
		os.Exit(1)
	}

	return nil, nil
}
