package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const apiURL = "https://api.mistral.ai/v1/chat/completions"

type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Response struct {
	Choices []Choice `json:"choices"`
}

type Choice struct {
	Message Message `json:"message"`
}

const promptPrefix = "Be brief.\n\n"

func main() {
	model := flag.String("model", "mistral-small-latest", "Mistral model to use")
	flag.Parse()

	prompt := strings.Join(flag.Args(), " ")
	if prompt == "" {
		fmt.Fprintln(os.Stderr, "Error: No prompt provided")
		os.Exit(1)
	}

	apiKey := os.Getenv("MISTRAL_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: MISTRAL_API_KEY not set")
		os.Exit(1)
	}

	req := Request{
		Model: *model,
		Messages: []Message{
			{Role: "user", Content: promptPrefix + prompt},
		},
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling request: %v\n", err)
		os.Exit(1)
	}

	reqBody := strings.NewReader(string(jsonBody))

	reqHTTP, err := http.NewRequest("POST", apiURL, reqBody)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}

	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(reqHTTP)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "API Error: %s\n%s\n", resp.Status, string(body))
		os.Exit(1)
	}

	var apiResp Response
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding response: %v\n", err)
		os.Exit(1)
	}

	if len(apiResp.Choices) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No choices in response")
		os.Exit(1)
	}

	fmt.Print(apiResp.Choices[0].Message.Content)
}
