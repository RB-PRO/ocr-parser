package ocr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ollamaChatRequest struct {
	Model    string         `json:"model"`
	Messages []ollamaMsg    `json:"messages"`
	Stream   bool           `json:"stream"`
	Format   any            `json:"format,omitempty"`
	Options  map[string]any `json:"options,omitempty"`
}

type ollamaMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatResponse struct {
	Model   string `json:"model"`
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Done bool `json:"done"`
}

type ApplicantFields struct {
	FIO              string `json:"fio"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	OrgAddress       string `json:"org_address"`
	OrgName          string `json:"org_name"`
	OrgActualAddress string `json:"org_actual_address"`
	INN              string `json:"inn"`
	OGRN             string `json:"ogrn"`
	Category         string `json:"category"`
	ActivitySphere   string `json:"activity_sphere"`
	Position         string `json:"position"`
	HeadFIO          string `json:"head_fio"`
	HeadPosition     string `json:"head_position"`
	HeadPhone        string `json:"head_phone"`
	ProblemEssence   string `json:"problem_essence"`
	SituationNote    string `json:"situation_note"`
	ProblemPageURL   string `json:"problem_page_url"`
}

func ExtractFields(ocrText string) (*ApplicantFields, error) {
	if strings.TrimSpace(ocrText) == "" {
		return nil, fmt.Errorf("пустой текст OCR")
	}

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"fio":                map[string]string{"type": "string"},
			"phone":              map[string]string{"type": "string"},
			"email":              map[string]string{"type": "string"},
			"org_address":        map[string]string{"type": "string"},
			"org_name":           map[string]string{"type": "string"},
			"org_actual_address": map[string]string{"type": "string"},
			"inn":                map[string]string{"type": "string"},
			"ogrn":               map[string]string{"type": "string"},
			"category":           map[string]string{"type": "string"},
			"activity_sphere":    map[string]string{"type": "string"},
			"position":           map[string]string{"type": "string"},
			"head_fio":           map[string]string{"type": "string"},
			"head_position":      map[string]string{"type": "string"},
			"head_phone":         map[string]string{"type": "string"},
			"problem_essence":    map[string]string{"type": "string"},
			"situation_note":     map[string]string{"type": "string"},
			"problem_page_url":   map[string]string{"type": "string"},
		},
		"required": []string{
			"fio", "phone", "email", "org_address", "org_name", "org_actual_address",
			"inn", "ogrn", "category", "activity_sphere", "position", "head_fio",
			"head_position", "head_phone", "problem_essence", "situation_note", "problem_page_url",
		},
		"additionalProperties": false,
	}

	prompt := fmt.Sprintf(`Извлеки из OCR-текста данные и верни только JSON строго по схеме.
Если поле не найдено, верни пустую строку.

OCR-текст:
%s`, ocrText)

	reqBody := ollamaChatRequest{
		Model: "qwen2.5:1.5b-instruct",
		Messages: []ollamaMsg{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
		Format: schema,
		Options: map[string]any{
			"temperature": 0,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации запроса: %w", err)
	}

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Post("http://localhost:11434/api/chat", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP-запроса к Ollama: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа Ollama: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama вернул статус %d: %s", resp.StatusCode, string(respBody))
	}
	// fmt.Println(string(respBody))

	var chatResp ollamaChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("ошибка разбора ответа Ollama: %w", err)
	}

	content := strings.TrimSpace(chatResp.Message.Content)
	content = stripMarkdownCodeFences(content)

	var fields ApplicantFields
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON из ответа Ollama (%s): %w", content, err)
	}

	return &fields, nil
}

// убирает ```json и ``` вокруг JSON
func stripMarkdownCodeFences(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 7 && string(s[:7]) == "```json" {
		s = s[7:]
		if last := len(s) - 3; last >= 0 && s[last:] == "```" {
			s = s[:last]
		}
	} else if len(s) >= 3 && string(s[:3]) == "```" {
		s = s[3:]
		if last := len(s) - 3; last >= 0 && s[last:] == "```" {
			s = s[:last]
		}
	}
	return string(bytes.TrimSpace([]byte(s)))
}
