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
	ImageFolder = "./"
	// ImageFolder = "images/"
	//ImageFolder = "images_test/"
)

const promt = `
ФИО заявителя
Телефон заявителя
EMAIL заявителя
Адрес организации
Наименование организации
Фактический адрес организации
ИНН
ОГРН(при наличии)
Категория
Сфера деятельности
Должность
ФИО Руководителя
Должность руководителя
Телефон руководителя
Суть проблемы
Пояснение к сложившейся ситуации
Страница проблемы на сайте
`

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

		//		appFields, err := ocr.ExtractFields(allText)
		//		if err != nil {
		//			fmt.Println("->> err", err)
		//			continue
		//		}
		//		if appFields == nil {
		//			fmt.Println("->> appFields == nil")
		//			continue
		//		}
		//
		//		fmt.Println(*appFields)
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
		imageName := e.Name()
		imageName = strings.ReplaceAll(imageName, ".jpg", "")
		imageName = strings.ReplaceAll(imageName, ".pkg", "")
		imageName = strings.ReplaceAll(imageName, ".jpeg", "")
		imageNameEntities := strings.Split(imageName, "-")
		if len(imageNameEntities) == 0 {
			continue
		}
		imageMap[imageNameEntities[0]] = append(imageMap[imageNameEntities[0]], e.Name())
	}
	return imageMap
}
