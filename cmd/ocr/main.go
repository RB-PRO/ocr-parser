package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/rb-pro/image-ocr/excel"
	"github.com/rb-pro/image-ocr/ocr"
)

const (
	ImageFolder = ".\\"
	//ImageFolder = "images/"
	//ImageFolder = "images_test/"
)

func main() {
	imageMap := scanImageFolder(ImageFolder)

	allTexts := make([]string, 0, len(imageMap))
	for _, images := range imageMap {
		var allText string
		for _, img := range images {
			text, err := ocr.ParseImageText(ImageFolder, img)
			if err != nil {
				allText += fmt.Sprintf("[Ошибка %s: %v]\n", img, err)
			} else {
				allText += fmt.Sprintf("--- %s ---\n%s\n\n", img, text)
			}

			fmt.Println("->", img)
		}

		allTexts = append(allTexts, allText)
	}

	excel.SaveAllTexts(allTexts)
}

func scanImageFolder(imagesFolder string) map[string][]string {
	entries, err := os.ReadDir(imagesFolder)
	if err != nil {
		log.Fatal(err)
	}

	imageMap := make(map[string][]string, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !(strings.Contains(e.Name(), ".jpeg") ||
			strings.Contains(e.Name(), ".png") ||
			strings.Contains(e.Name(), ".jpg")) {
			continue
		}
		imageName := e.Name()
		imageName = strings.ReplaceAll(imageName, ".jpg", "")
		imageName = strings.ReplaceAll(imageName, ".png", "")
		imageName = strings.ReplaceAll(imageName, ".jpeg", "")
		imageNameEntities := strings.Split(imageName, "-")
		if len(imageNameEntities) == 0 {
			continue
		}
		imageMap[imageNameEntities[0]] = append(imageMap[imageNameEntities[0]], e.Name())
	}
	return imageMap
}
