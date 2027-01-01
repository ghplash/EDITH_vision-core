package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/sendImage", POSTInputImage)

	fmt.Println("Starting server in port :1010")
	err := http.ListenAndServe(":1010", nil)
	if err != nil {
		fmt.Println("Error with starting server.")
	}
}

//Data

const maxBytes = 5 << 20

//Data structs

var client = &http.Client{
	Timeout: 60 * time.Second,
}

// Requesr to LLM
type LLMRequest struct {
	Model       string
	Messages    []Message
	MaxTokens   int
	Temperature float64
}

type Message struct {
	Role    string
	Content any
}

type ContentPart struct {
	Type  string
	Text  string
	Image *ImageUrl
}

type ImageUrl struct {
	Url string
}

// Responce from LLM

type LLMResponse struct {
	ID      string
	Choices []Choice
	Error   *APIError
}

type Choice struct {
	Message ResponseMessage
}

type ResponseMessage struct {
	Role    string
	Content string
}

type APIError struct {
	Message string
	Type    string
}
