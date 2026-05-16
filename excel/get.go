package excel

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ReadAllTextsFromExcel открывает xlsx-файл, ищет колонку "Весь OCR текст"
// по заголовку в первой строке и возвращает срез всех текстов (без заголовка).
func ReadAllTextsFromExcel(filename, sheetName string) ([]string, error) {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл %s: %w", filename, err)
	}
	defer f.Close()

	// Проверка существования листа
	sheets := f.GetSheetList()
	found := false
	for _, s := range sheets {
		if s == sheetName {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("лист '%s' не найден в файле", sheetName)
	}

	// Получаем все строки
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать строки: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("лист '%s' пуст", sheetName)
	}

	// Ищем индекс колонки "Весь OCR текст" по заголовку
	headerRow := rows[0]
	targetColIdx := -1
	for i, header := range headerRow {
		if strings.TrimSpace(header) == "Весь OCR текст" {
			targetColIdx = i
			break
		}
	}
	if targetColIdx == -1 {
		return nil, fmt.Errorf("колонка 'Весь OCR текст' не найдена")
	}

	// Собираем значения из найденной колонки, пропуская заголовок
	var texts []string
	for _, row := range rows[1:] {
		if targetColIdx < len(row) {
			texts = append(texts, row[targetColIdx])
		} else {
			texts = append(texts, "") // если в этой строке ячейка пуста
		}
	}
	return texts, nil
}
