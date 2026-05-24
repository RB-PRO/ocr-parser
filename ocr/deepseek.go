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

type chatRequest struct {
	Model    string         `json:"model"`
	Messages []ollMessage   `json:"messages"`
	Stream   bool           `json:"stream"`
	Options  map[string]any `json:"options,omitempty"`
}

type ollMessage struct {
	Role    string   `json:"role"`
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

type ollamaResponse struct {
	Model   string `json:"model"`
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Done       bool   `json:"done"`
	DoneReason string `json:"done_reason"`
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

	reqBody := chatRequest{
		Model: "deepseek-ocr",
		Messages: []ollMessage{
			{
				Role:    "user",
				Content: "Free OCR. Return only the text from the image.",
				Images:  images,
			},
		},
		Stream: false,
		Options: map[string]any{
			"temperature": 0,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Post("http://localhost:11434/api/chat", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("ошибка HTTP-запроса: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("сервер вернул статус %d: %s", resp.StatusCode, string(respBody))
	}

	var ollamaResp ollamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return "", fmt.Errorf("ошибка разбора ответа: %w", err)
	}

	text := strings.TrimSpace(ollamaResp.Message.Content)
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
