package main

import (
	"fmt"
	"log"

	"github.com/rb-pro/image-ocr/excel"
	"github.com/rb-pro/image-ocr/ocr"
)

func main() {
	allTexts, err := excel.ReadAllTextsFromExcel("ocr_results.xlsx", "OCR Результаты")
	if err != nil {
		log.Fatalln(err)
	}

	appFields := make([]ocr.ApplicantFields, 0, len(allTexts))
	for i, allText := range allTexts {
		fmt.Println("->", i)
		appField, err := ocr.ExtractFields(allText)
		if err != nil {
			fmt.Println("err", i, err)
			continue
		}
		if appField == nil {
			fmt.Println("appField is nil")
			continue
		}

		appFields = append(appFields, *appField)
	}

	if err := excel.SaveFields("ocr_results.xlsx", appFields); err != nil {
		log.Fatalln(err)
	}

}
