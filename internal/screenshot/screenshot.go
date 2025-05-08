package screenshot

import (
	"image"
	"image/png"
	"os"
)

type ScreenshotHolder struct {
	Image image.Image
}

func (s *ScreenshotHolder) Save(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	err = png.Encode(file, s.Image)
	if err != nil {
		return err
	}

	return nil
}
