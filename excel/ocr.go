package excel

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func SaveAllTexts(allTexts []string) string {
	// Создаём новый Excel-файл
	f := excelize.NewFile()
	sheetName := "OCR Результаты"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		log.Fatalf("Ошибка создания листа: %v", err)
	}
	f.SetActiveSheet(index)

	// Удаляем дефолтный лист "Sheet1", если он остался
	if sheetName != "Sheet1" {
		f.DeleteSheet("Sheet1")
	}

	headers := []string{
		"Весь OCR текст",
	}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	row := 2 // начинаем со второй строки

	for _, allText := range allTexts {

		// Заполняем строку Excel
		col := 1
		setCell := func(value string) {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellValue(sheetName, cell, value)
			col++
		}

		setCell(allText)

		row++
	}

	// Сохраняем файл
	outputPath := "ocr_results.xlsx"
	if err := f.SaveAs(outputPath); err != nil {
		log.Fatalf("Не удалось сохранить Excel: %v", err)
	}
	fmt.Printf("Результаты сохранены в %s\n", outputPath)

	return outputPath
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
		// Убираем расширения .jpg, .jpeg, .png
		base := imageName
		base = strings.TrimSuffix(base, ".jpg")
		base = strings.TrimSuffix(base, ".jpeg")
		base = strings.TrimSuffix(base, ".png")
		imageNameEntities := strings.Split(base, "-")
		if len(imageNameEntities) == 0 {
			continue
		}
		imageMap[imageNameEntities[0]] = append(imageMap[imageNameEntities[0]], e.Name())
	}
	return imageMap
}
