package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func CreateReqToLLM(base64Image string) LLMRequest {
	request := LLMRequest{
		Model:       "ministral-8b-latest",
		MaxTokens:   120,
		Temperature: 0.2,
		Messages: []Message{
			{
				Role:    "system",
				Content: "What's up",
			},
			{
				Role: "user",
				Content: []ContentPart{
					{
						Type: "text",
						Text: "What is it?",
					},
					{
						Type: "image_url",
						Image: &ImageUrl{
							Url: "data:image/jpeg;base64," + base64Image,
						},
					},
				},
			},
		},
	}
	return request
}

func GetAPIKey() (string, error) {
	_ = godotenv.Load()

	apiKey, exist := os.LookupEnv("MISTRAL_API_KEY")
	if !exist || apiKey == "" {
		return "", errors.New("API_KEY not found")
	}

	return apiKey, nil
}

func SendReqToLLM(request LLMRequest) error {
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest("POST", "https://api.mistral.ai/v1/chat/completions", bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	apiKey, err := GetAPIKey()
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "aplicartion/json")
	req.Header.Set("Authorization", "Bearer " + apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
