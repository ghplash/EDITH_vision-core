package main

import (
	"bytes"
	"encoding/json"
	"errors"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func CreateReqToLLM(base64Str string) (LLMRequest, error) {
	if base64Str == "" {
		return LLMRequest{}, errors.New("Base64 string can`t be empty")
	}
	request := LLMRequest{
		Model:       "ministral-8b-latest",
		MaxTokens:   120,
		Temperature: 0.2,
		Messages: []Message{
			{
				Role:    "system",
				Content: "Отвечай кратко, строго по делу, максимум 1-2 предложениями.",
			},
			{
				Role: "user",
				Content: []ContentPart{
					{
						Type: "text",
						Text: "Что ты видишь на картинке?",
					},
					{
						Type: "image_url",
						Image: &ImageUrl{
							Url: "data:image/jpeg;base64," + base64Str,
						},
					},
				},
			},
		},
	}
	return request, nil
}

func GetAPIKey() (string, error) {
	_ = godotenv.Load()

	apiKey, exist := os.LookupEnv("MISTRAL_API_KEY")
	if !exist || apiKey == "" {
		return "", errors.New("API_KEY not found")
	}

	return apiKey, nil
}

func SendReqToLLM(request LLMRequest) (*http.Response, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	req, err := http.NewRequest("POST", "https://api.mistral.ai/v1/chat/completions", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	apiKey, err := GetAPIKey()
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, errors.New("Status code is not OK")
	}

	return resp, nil
}

func TakeRespFromLLM(response *http.Response) error {
	return bytes.ErrTooLarge
}
