//go:build linux

package screenshot

func captureScreenshotWayland() (*ScreenshotHolder, error) {
	geom := newGrimRectLegacy()

	return geom.captureScreenshotGrim()
}
