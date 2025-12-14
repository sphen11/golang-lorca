package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type MCQDetector struct {
	apiKey     string
	httpClient *http.Client
}

type MCQResult struct {
	IsMCQ       bool
	Answer      string
	Explanation string
}

type anthropicRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	Content []content `json:"content"`
}

type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func NewMCQDetector(apiKey string) *MCQDetector {
	return &MCQDetector{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (d *MCQDetector) AnalyzeText(text string) (*MCQResult, error) {
	prompt := fmt.Sprintf(`Analyze the following text and determine if it contains a multiple choice question.

Text:
%s

Instructions:
1. Determine if this is a multiple choice question (MCQ) with options labeled A, B, C, D, or similar
2. If it IS an MCQ, identify the correct answer
3. Provide a brief explanation if possible

Respond in the following JSON format:
{
  "is_mcq": true/false,
  "answer": "A" or "B" or "C" or "D" (only if is_mcq is true, otherwise empty string),
  "explanation": "brief explanation" (optional)
}

Only respond with the JSON, nothing else.`, text)

	reqBody := anthropicRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 1024,
		Messages: []message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", d.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp anthropicResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(apiResp.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Parse the JSON response from Claude
	responseText := apiResp.Content[0].Text

	// Extract JSON from response (handle potential markdown code blocks)
	responseText = strings.TrimSpace(responseText)
	if strings.HasPrefix(responseText, "```json") {
		responseText = strings.TrimPrefix(responseText, "```json")
		responseText = strings.TrimSuffix(responseText, "```")
		responseText = strings.TrimSpace(responseText)
	} else if strings.HasPrefix(responseText, "```") {
		responseText = strings.TrimPrefix(responseText, "```")
		responseText = strings.TrimSuffix(responseText, "```")
		responseText = strings.TrimSpace(responseText)
	}

	var result struct {
		IsMCQ       bool   `json:"is_mcq"`
		Answer      string `json:"answer"`
		Explanation string `json:"explanation"`
	}

	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return nil, fmt.Errorf("failed to parse MCQ result: %w (response: %s)", err, responseText)
	}

	return &MCQResult{
		IsMCQ:       result.IsMCQ,
		Answer:      strings.ToUpper(strings.TrimSpace(result.Answer)),
		Explanation: result.Explanation,
	}, nil
}
