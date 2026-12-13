package category

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pingo/internal/models"
)

const model = "@cf/google/gemma-4-26b-a4b-it"

type Cloudflare struct {
	accountID string
	token     string
	client    *http.Client
	endpoint  string
}

func NewCloudflare(accountID, token string) *Cloudflare {
	return &Cloudflare{
		accountID: accountID,
		token:     token,
		client:    &http.Client{Timeout: 8 * time.Second},
		endpoint:  "https://api.cloudflare.com/client/v4/accounts/" + accountID + "/ai/run/" + model,
	}
}

func (c *Cloudflare) Classify(ctx context.Context, name string) (string, error) {
	if c.accountID == "" || c.token == "" {
		return "", errors.New("Cloudflare credentials are not configured")
	}
	requestBody := map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": "Classify a subscription service into exactly one Russian category: Развлечения, Обучение, Связь и облако, Здоровье и спорт, Работа и сервисы, Другое. Music, film, video and games are Развлечения. Reply with the category only, without punctuation or explanation. If unsure, reply Другое."},
			{"role": "user", "content": name},
		},
		"max_tokens":           30,
		"chat_template_kwargs": map[string]bool{"enable_thinking": false},
	}
	encoded, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(encoded))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Cloudflare AI returned HTTP %d", response.StatusCode)
	}
	var payload struct {
		Success bool `json:"success"`
		Result  struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"result"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return "", err
	}
	if !payload.Success || len(payload.Result.Choices) == 0 {
		return "", errors.New("Cloudflare AI returned no category")
	}
	answer := strings.Trim(payload.Result.Choices[0].Message.Content, " \n\t\r\"'`.,«»")
	if !models.ValidSubscriptionCategory(answer) {
		return "", errors.New("Cloudflare AI returned an unknown category")
	}
	return answer, nil
}
