package excel

import (
	"fmt"
	"log"
	"strconv"

	"github.com/rb-pro/image-ocr/ocr"
	"github.com/xuri/excelize/v2"
)

func SaveFields(filename string, appFields []ocr.ApplicantFields) error {
	// Создаём новый Excel-файл

	f, err := excelize.OpenFile(filename)
	if err != nil {
		return fmt.Errorf("dont open file: %w", err)
	}
	sheetName := "main"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		log.Fatalf("Ошибка создания листа: %v", err)
	}
	f.SetActiveSheet(index)

	// Заголовки столбцов
	headers := []string{
		"Документ",
		"ФИО заявителя",
		"Телефон заявителя",
		"EMAIL заявителя",
		"Адрес организации",
		"Наименование организации",
		"Фактический адрес организации",
		"ИНН",
		"ОГРН",
		"Категория",
		"Сфера деятельности",
		"Должность",
		"ФИО Руководителя",
		"Должность руководителя",
		"Телефон руководителя",
		"Суть проблемы",
		"Пояснение к сложившейся ситуации",
		"Страница проблемы на сайте",
	}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	// Удаляем дефолтный лист "Sheet1", если он остался
	if sheetName != "Sheet1" {
		f.DeleteSheet("Sheet1")
	}

	row := 2 // начинаем со второй строки

	for docID, appField := range appFields {

		// Заполняем строку Excel
		col := 1
		setCell := func(value string) {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellValue(sheetName, cell, value)
			col++
		}

		setCell(strconv.Itoa(docID))
		setCell(appField.FIO)
		setCell(appField.Phone)
		setCell(appField.Email)
		setCell(appField.OrgAddress)
		setCell(appField.OrgName)
		setCell(appField.OrgActualAddress)
		setCell(appField.INN)
		setCell(appField.OGRN)
		setCell(appField.Category)
		setCell(appField.ActivitySphere)
		setCell(appField.Position)
		setCell(appField.HeadFIO)
		setCell(appField.HeadPosition)
		setCell(appField.HeadPhone)
		setCell(appField.ProblemEssence)
		setCell(appField.SituationNote)
		setCell(appField.ProblemPageURL)

		row++
	}

	// Сохраняем файл
	outputPath := "ocr_results.xlsx"
	if err := f.Save(); err != nil {
		return fmt.Errorf("Не удалось сохранить Excel: %v", err)
	}
	fmt.Printf("Результаты сохранены в %s\n", outputPath)

	return nil
}
