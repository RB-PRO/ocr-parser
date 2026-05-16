package ocr

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type responseFormat struct {
	Type string `json:"type"`
}

type chatRequest struct {
	Model          string          `json:"model"`
	Messages       []message       `json:"messages"`
	MaxTokens      int             `json:"max_tokens"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type message struct {
	Role    string        `json:"role"`
	Content []contentPart `json:"content"`
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// ParseImageText отправляет изображения в DeepSeek-OCR и возвращает извлечённый текст
func ParseImageText(ImageFolder string, imagePaths ...string) (string, error) {
	if len(imagePaths) == 0 {
		return "", fmt.Errorf("не передано ни одного изображения")
	}

	var content []contentPart
	content = append(content, contentPart{
		Type: "text",
		Text: "Free OCR.",
	})

	for _, path := range imagePaths {
		// fullPath := ImageFolder + path
		preprocessedPath, err := preprocessImage(ImageFolder, path)
		if err != nil {
			return "", fmt.Errorf("ошибка предобработки изображения %s: %w", path, err)
		}

		// fmt.Println("->>>", preprocessedPath, "=", fullPath)
		// defer os.Remove(preprocessedPath)

		base64Str, err := encodeFileToBase64(preprocessedPath)
		if err != nil {
			return "", fmt.Errorf("ошибка кодирования %s: %w", path, err)
		}
		mime := "image/jpeg"
		if strings.HasSuffix(strings.ToLower(path), ".png") {
			mime = "image/png"
		} else if strings.HasSuffix(strings.ToLower(path), ".gif") {
			mime = "image/gif"
		}
		dataURL := fmt.Sprintf("data:%s;base64,%s", mime, base64Str)
		content = append(content, contentPart{
			Type: "image_url",
			ImageURL: &imageURL{
				URL: dataURL,
			},
		})
	}

	reqBody := chatRequest{
		Model: "deepseek-ai/DeepSeek-OCR-2",
		Messages: []message{
			{
				Role:    "user",
				Content: content,
			},
		},
		MaxTokens: 4096,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	url := "http://localhost:8001/v1/chat/completions"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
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

	var chatResp chatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("ошибка разбора ответа: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("ответ не содержит choices")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func encodeFileToBase64(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
