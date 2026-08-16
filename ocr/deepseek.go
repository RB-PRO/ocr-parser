package ocr

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Используем /api/generate вместо /api/chat
type generateRequest struct {
	Model   string         `json:"model"`
	Prompt  string         `json:"prompt"`
	Images  []string       `json:"images,omitempty"`
	Stream  bool           `json:"stream"`
	Options map[string]any `json:"options,omitempty"`
}

// Ответ от /api/generate
type generateResponse struct {
	Response   string `json:"response"`
	Done       bool   `json:"done"`
	DoneReason string `json:"done_reason,omitempty"`
}

func ParseImageText(imageFolder string, imagePaths ...string) (string, error) {
	if len(imagePaths) == 0 {
		return "", fmt.Errorf("не передано ни одного изображения")
	}

	images := make([]string, 0, len(imagePaths))
	for _, path := range imagePaths {
		fullPath := filepath.Join(imageFolder, path)
		encoded, err := encodeFileToBase64(fullPath)
		if err != nil {
			return "", fmt.Errorf("ошибка кодирования %s: %w", path, err)
		}
		images = append(images, encoded)
	}

	// Правильный промпт для deepseek-ocr
	prompt := "\nExtract all text from this image and convert it to markdown."

	reqBody := generateRequest{
		Model:  "deepseek-ocr", // Указываем точную модель
		Prompt: prompt,
		Images: images,
		Stream: false,
		Options: map[string]any{
			"temperature": 0,
			"num_predict": 4096, // Увеличиваем лимит токенов для длинных документов
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	client := &http.Client{Timeout: 5 * time.Minute}

	// Используем /api/generate вместо /api/chat
	resp, err := client.Post(
		"http://localhost:11434/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("ошибка HTTP-запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("сервер вернул статус %d: %s", resp.StatusCode, string(body))
	}

	// Для /api/generate ответ может приходить частями, если stream=true
	// Но мы установили stream=false, поэтому читаем весь ответ сразу
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	var ollamaResp generateResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return "", fmt.Errorf("ошибка разбора ответа: %w", err)
	}

	text := strings.TrimSpace(ollamaResp.Response)
	if text == "" {
		return "", fmt.Errorf("модель вернула пустой ответ, done_reason=%s", ollamaResp.DoneReason)
	}

	return text, nil
}

func encodeFileToBase64(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
