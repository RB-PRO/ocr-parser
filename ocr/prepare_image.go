package ocr

import (
	"image/color"
	"os"

	"github.com/disintegration/imaging"
)

func preprocessImage(ImageFolder string, path string) (string, error) {
	os.MkdirAll(ImageFolder+"prepare", os.ModePerm)
	img, err := imaging.Open(ImageFolder + path)
	if err != nil {
		return "", err
	}
	gray := imaging.Grayscale(img)
	contrast := imaging.AdjustContrast(gray, 70) // повышаем контраст

	threshold := 30
	binary := imaging.AdjustFunc(contrast, func(c color.NRGBA) color.NRGBA {
		r, g, b, _ := c.RGBA() // _ игнорируем альфа-канал
		grayVal := (r + g + b) / 3 >> 8
		if grayVal < uint32(threshold) {

			return color.NRGBA{A: 255}
		}
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	})

	// tmp, err := os.CreateTemp("", "ocr_preproc_*.png")
	// if err != nil {
	// 	return "", err
	// }
	// defer tmp.Close()

	// err = imaging.Save(binary, tmp.Name())
	// if err != nil {
	// 	os.Remove(tmp.Name())
	// 	return "", err
	// }

	err = imaging.Save(binary, ImageFolder+"prepare/"+path)
	if err != nil {
		return "", err
	}
	return ImageFolder + "prepare/" + path, nil
}
