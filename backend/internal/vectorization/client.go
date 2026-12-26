package vectorization

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultURL   = "http://127.0.0.1:1235/v1/embeddings"
	DefaultModel = "text-embedding-multilingual-e5-large-instruct"
)

var defaultClient = NewClient(DefaultURL, DefaultModel)

// Client получает векторные представления текста через OpenAI-совместимый API.
type Client struct {
	url    string
	model  string
	client *http.Client
}

// NewClient создаёт клиент векторизации. Пустые URL и модель заменяются
// значениями по умолчанию.
func NewClient(url, model string) *Client {
	if strings.TrimSpace(url) == "" {
		url = DefaultURL
	}
	if strings.TrimSpace(model) == "" {
		model = DefaultModel
	}
	return &Client{
		url:    strings.TrimSpace(url),
		model:  strings.TrimSpace(model),
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// Vectorize получает вектор для текста с настройками LM Studio по умолчанию.
func Vectorize(ctx context.Context, text string) ([]float32, error) {
	return defaultClient.Embed(ctx, text)
}

type embeddingsRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

type embeddingsResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed возвращает вектор для одного текста.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("текст для векторизации не может быть пустым")
	}

	payload, err := json.Marshal(embeddingsRequest{Model: c.model, Input: text})
	if err != nil {
		return nil, fmt.Errorf("сформировать запрос векторизации: %w", err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.url,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("создать запрос векторизации: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("запрос векторизации: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = response.Status
		}
		return nil, fmt.Errorf("векторизация вернула ошибку: %s", message)
	}

	var parsed embeddingsResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 10<<20)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("разобрать ответ векторизации: %w", err)
	}
	if len(parsed.Data) == 0 || len(parsed.Data[0].Embedding) == 0 {
		return nil, fmt.Errorf("векторизация вернула пустой вектор")
	}
	return parsed.Data[0].Embedding, nil
}
