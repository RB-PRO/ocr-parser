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
			"fio": map[string]any{
				"type":        "string",
				"description": "ФИО заявителя полностью. Ищи в начале документа после слов 'ЧЕЛЬЦОВА ЛАРИСА СЕРГЕЕВНА' или аналогичных",
			},
			"phone": map[string]any{
				"type":        "string",
				"description": "Контактный телефон заявителя. Ищи рядом с 'Телефон:' после ФИО заявителя. В примере это '+7 (918) 002-23-44'",
			},
			"email": map[string]any{
				"type":        "string",
				"description": "Email заявителя. Ищи рядом с 'Email:' после ФИО заявителя",
			},
			"org_address": map[string]any{
				"type":        "string",
				"description": "Юридический адрес организации. Ищи после 'юридическому адресу:'",
			},
			"org_name": map[string]any{
				"type":        "string",
				"description": "Полное наименование организации. Ищи после 'Наименование организации:'",
			},
			"org_actual_address": map[string]any{
				"type":        "string",
				"description": "Фактический адрес организации. Ищи после 'Фактический адрес организации:'",
			},
			"inn": map[string]any{
				"type":        "string",
				"description": "ИНН организации. Ищи после 'ИНН / ОГРН:'",
			},
			"ogrn": map[string]any{
				"type":        "string",
				"description": "ОГРН организации. Может быть указан вместе с ИНН через /",
			},
			"category": map[string]any{
				"type":        "string",
				"description": "Категория заявителя: 'Юридическое лицо', 'Индивидуальный предприниматель', 'Самозанятый', 'Физическое лицо'. Если не указано - пустая строка",
			},
			"activity_sphere": map[string]any{
				"type":        "string",
				"description": "Сфера деятельности организации. Если не указана - пустая строка",
			},
			"position": map[string]any{
				"type":        "string",
				"description": "Должность заявителя в организации. Ищи после 'Должность:'",
			},
			"head_fio": map[string]any{
				"type":        "string",
				"description": "ФИО руководителя организации. Ищи после 'Руководитель:'",
			},
			"head_position": map[string]any{
				"type":        "string",
				"description": "Должность руководителя организации. Обычно не указывается, если нет - пустая строка",
			},
			"head_phone": map[string]any{
				"type":        "string",
				"description": "Контактный телефон руководителя организации. ОЧЕНЬ ВАЖНО: это НЕ телефон заявителя. Если в тексте нет отдельного телефона руководителя, оставь пустую строку. НЕ копируй телефон заявителя!",
			},
			"problem_essence": map[string]any{
				"type":        "string",
				"description": "Суть проблемы в одном предложении. Ищи после 'Суть моей проблемы:'",
			},
			"situation_note": map[string]any{
				"type":        "string",
				"description": "Развернутое описание ситуации. Сохрани все важные детали: даты, номера документов, факты нарушения. Бери из раздела 'Пояснения к сложившейся ситуации:'",
			},
			"problem_page_url": map[string]any{
				"type":        "string",
				"description": "URL страницы, где размещена проблема. Если нет - пустая строка",
			},
		},
		"required": []string{
			"fio", "phone", "email", "org_address", "org_name", "org_actual_address",
			"inn", "ogrn", "category", "activity_sphere", "position", "head_fio",
			"head_position", "head_phone", "problem_essence", "situation_note", "problem_page_url",
		},
		"additionalProperties": false,
	}

	prompt := fmt.Sprintf(`Ты — интеллектуальный помощник по извлечению данных из документов.

Задача: Извлеки структурированную информацию из OCR-текста и верни ТОЛЬКО JSON-объект, строго соответствующий схеме.

КРИТИЧЕСКИ ВАЖНЫЕ ПРАВИЛА:
1. phone и head_phone — это РАЗНЫЕ номера телефонов:
   - phone — телефон ЗАЯВИТЕЛЯ (человека, который подает заявление)
   - head_phone — телефон РУКОВОДИТЕЛЯ ОРГАНИЗАЦИИ

2. Если в тексте нет отдельного телефона руководителя — поле head_phone ДОЛЖНО БЫТЬ ПУСТОЙ СТРОКОЙ
3. НИКОГДА не копируй phone в head_phone! Это разные люди!

Задача: Извлеки структурированную информацию из OCR-текста и верни ТОЛЬКО JSON-объект, строго соответствующий схеме.

Правила извлечения:
1. Внимательно проанализируй весь текст
2. Для каждого поля найди соответствующую информацию
3. Если информация отсутствует, верни пустую строку ""
4. Очисти данные от лишних пробелов и спецсимволов
5. Телефоны приводи к единому формату (если возможно)
6. Email должен быть валидным

Обрати особое внимание на:
- category: определи категорию заявителя (Юридическое лицо, Индивидуальный предприниматель, Самозанятый, Физическое лицо)
- situation_note: сохрани все важные детали, даты, номера документов, факты

OCR-текст для анализа:
---
%s
---

Верни ТОЛЬКО JSON, без пояснений, без маркдауна.`, ocrText)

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
			"temperature": 0.1,
			"num_predict": 2048,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации запроса: %w", err)
	}

	client := &http.Client{Timeout: 3 * time.Minute}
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

	var chatResp ollamaChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("ошибка разбора ответа Ollama: %w", err)
	}

	content := strings.TrimSpace(chatResp.Message.Content)
	if content == "" {
		return nil, fmt.Errorf("модель вернула пустой ответ")
	}

	content = stripMarkdownCodeFences(content)
	content = strings.Trim(content, `"`)

	var fields ApplicantFields
	if err := json.Unmarshal([]byte(content), &fields); err != nil {
		fmt.Printf("Ошибка парсинга JSON. Контент: %s\n", content)
		return nil, fmt.Errorf("ошибка парсинга JSON из ответа Ollama: %w", err)
	}

	// Дополнительная валидация: если head_phone равен phone, зануляем head_phone
	// Это защита от случая, когда модель все-таки скопировала телефон
	if fields.HeadPhone == fields.Phone && fields.Phone != "" {
		fmt.Println("Предупреждение: head_phone был скопирован из phone, очищаем")
		fields.HeadPhone = ""
	}

	return &fields, nil
}

// stripMarkdownCodeFences убирает ```json и ``` вокруг JSON
func stripMarkdownCodeFences(s string) string {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
		if strings.HasSuffix(s, "```") {
			s = strings.TrimSuffix(s, "```")
		}
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		if strings.HasSuffix(s, "```") {
			s = strings.TrimSuffix(s, "```")
		}
	}

	return strings.TrimSpace(s)
}
