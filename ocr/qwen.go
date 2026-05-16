package ocr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// структура ответа от чат-модели (такая же, как для OCR)
type qwenResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// поля, которые мы хотим извлечь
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

// ExtractFields отправляет текст в Qwen и возвращает заполненную структуру
func ExtractFields(ocrText string) (*ApplicantFields, error) {
	if ocrText == "" {
		return nil, fmt.Errorf("пустой текст OCR")
	}

	// промпт с требованием вернуть JSON
	prompt := fmt.Sprintf(`Извлеки из текста OCR перечисленные поля и верни **только** JSON-объект, без каких-либо дополнительных пояснений. Схема:
{
  "fio": "ФИО заявителя",
  "phone": "Телефон заявителя",
  "email": "EMAIL заявителя",
  "org_address": "Адрес организации",
  "org_name": "Наименование организации",
  "org_actual_address": "Фактический адрес организации",
  "inn": "ИНН",
  "ogrn": "ОГРН",
  "category": "Категория",
  "activity_sphere": "Сфера деятельности",
  "position": "Должность",
  "head_fio": "ФИО Руководителя",
  "head_position": "Должность руководителя",
  "head_phone": "Телефон руководителя",
  "problem_essence": "Суть проблемы",
  "situation_note": "Пояснение к сложившейся ситуации",
  "problem_page_url": "Страница проблемы на сайте"
}
Если поле не найдено в тексте, оставь пустую строку.
Текст OCR:
%s`, ocrText)

	reqBody := chatRequest{
		Model: "Qwen/Qwen2.5-1.5B-Instruct",
		Messages: []message{
			{
				Role: "user",
				Content: []contentPart{
					{Type: "text", Text: prompt},
				},
			},
		},
		MaxTokens:      1024,
		ResponseFormat: &responseFormat{Type: "json_object"},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации запроса: %w", err)
	}

	// Qwen запущен на порту 8002
	resp, err := http.Post("http://localhost:8002/v1/chat/completions", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP-запроса к Qwen: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа Qwen: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Qwen вернул статус %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp qwenResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("ошибка разбора ответа Qwen: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("пустой ответ от Qwen")
	}

	content := chatResp.Choices[0].Message.Content

	// Иногда модель оборачивает JSON в ```json ... ```
	content = stripMarkdownCodeFences(content)

	var fields ApplicantFields
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON из ответа Qwen (%s): %w", content, err)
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
