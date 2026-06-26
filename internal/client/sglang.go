package client

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/abubakar508/go-unlimited-ocr/internal/image"
)

const (
	ServedModelName   = "Unlimited-OCR"
	ServerURL         = "http://127.0.0.1:10000"
	Host              = "0.0.0.0"
	Port              = 10000
	ServerTimeout     = 300 // seconds
	PDFDPI            = 300
	AttentionBackend  = "fa3"
	PageSize          = 1
	MemFractionStatic = 0.8
	Prompt            = "document parsing."
	Temperature       = 0
	ContextLength     = 32768
	NoRepeatNGramSize = 35
	NgramWindow       = 128
	RequestTimeout    = 1200 // seconds
	MaxRetries        = 5
)

type SGLangClient struct {
	client *http.Client
	url    string
}

func NewSGLangClient() *SGLangClient {
	return &SGLangClient{
		client: &http.Client{Timeout: time.Duration(RequestTimeout) * time.Second},
		url:    fmt.Sprintf("%s/v1/chat/completions", ServerURL),
	}
}

type Message struct {
	Role    string        `json:"role"`
	Content []interface{} `json:"content"`
}

type Payload struct {
	Model                string      `json:"model"`
	Messages             []Message   `json:"messages"`
	Temperature          float64     `json:"temperature"`
	Stream               bool        `json:"stream"`
	ImagesConfig         interface{} `json:"images_config,omitempty"`
	CustomLogitProcessor string      `json:"custom_logit_processor,omitempty"`
}

type TextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type SSESlice struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func (c *SGLangClient) InferOne(imgPath string, imageMode string) (string, error) {
	encImage, err := image.EncodeToBase64(imgPath)
	if err != nil {
		return "", err
	}

	content := []interface{}{
		encImage,
		TextContent{Type: "text", Text: Prompt},
	}

	payload := Payload{
		Model:       ServedModelName,
		Messages:    []Message{{Role: "user", Content: content}},
		Temperature: Temperature,
		Stream:      true,
	}

	if imageMode == "gundam" {
		payload.ImagesConfig = map[string]interface{}{"mode": "gundam"}
	}

	customLogit := fmt.Sprintf(`{"no_repeat_ngram_size": %d, "ngram_window": %d}`, NoRepeatNGramSize, NgramWindow)
	payload.CustomLogitProcessor = customLogit

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	var resp *http.Response
	for i := 0; i < MaxRetries; i++ {
		req, _ := http.NewRequest("POST", c.url, bytes.NewBuffer(payloadBytes))
		req.Header.Set("Content-Type", "application/json")
		resp, err = c.client.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(time.Duration(i+1) * 2 * time.Second)
	}

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") && line != "data: [DONE]" {
			dataStr := strings.TrimPrefix(line, "data: ")
			var slice SSESlice
			if err := json.Unmarshal([]byte(dataStr), &slice); err == nil && len(slice.Choices) > 0 {
				result += slice.Choices[0].Delta.Content
			}
		}
	}

	return result, scanner.Err()
}
