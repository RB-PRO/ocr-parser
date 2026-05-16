```bash
docker compose down && docker compose up -d --force-recreate --remove-orphans

docker logs vllm-ocr -f
```

docker compose down && docker compose up -d --force-recreate --remove-orphans && docker logs vllm-ocr -f


```bash
GOOS=windows GOARCH=amd64 go build -o ocr.exe cmd/ocr/main.go
GOOS=windows GOARCH=amd64 go build -o parser.exe cmd/parser/main.go
``` 

Есть две програмки:
 - ocr.exe - для парсинга фоток и сохранения в текста в excel;
 - parser.exe - парсинг полученного текста в структуру excel.

Они пользуются разными нейросетями.

По шагам:
 1. Раскидываем файлы в формате 2-1.jpg, где 2 - это номер лида, а 1 - это номер фотки лида
 2. Закидываем програмки в папку с фотками
 3. Запускаем deepseek-ocr `docker compose down && docker compose up -d vllm-ocr --force-recreate --remove-orphans && docker logs vllm-ocr -f`
 4. Запускаем ocr.exe
 5. Запускаем qwen `docker compose down && docker compose up -d --force-recreate --remove-orphans && docker logs vllm-qwen -f`
 6. Запускаем parser.exe
 