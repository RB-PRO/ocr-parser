## Инструкция

Установка ollama
```bash
irm https://ollama.com/install.ps1 | iex
```

### Билд
```bash
GOOS=windows GOARCH=amd64 go build -o ocr.exe cmd/ocr/main.go
GOOS=windows GOARCH=amd64 go build -o parser.exe cmd/parser/main.go
```

### Применение
Есть две програмки:
 - ocr.exe - для парсинга фоток и сохранения в текста в excel;
 - parser.exe - парсинг полученного текста в структуру excel.

Они пользуются разными нейросетями.

По шагам:
 1. Раскидываем файлы в формате 2-1.jpg, где 2 - это номер лида, а 1 - это номер фотки лида
 2. Закидываем програмки(ocr.exe, parser.exe) в папку с фотками
 3. Убедиться, что ничего не запущено `ollama ps`
 4. Запускаем deepseek-ocr `ollama run deepseek-ocr:latest`
 5. Запускаем ocr.exe в папке с фотками
 6. Останавливаем deepseek-ocr `ollama stop deepseek-ocr:latest`
 7. Запускаем qwen `ollama run qwen2.5:1.5b-instruct`
 8. Запускаем parser.exe в папке с фотками
 9. Останавливаем qwen `ollama stop qwen2.5:1.5b-instruct`
