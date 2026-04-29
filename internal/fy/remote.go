package fy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Messages            []chatMessage `json:"messages"`
	MaxCompletionTokens int           `json:"max_completion_tokens,omitempty"`
	Model               string        `json:"model,omitempty"`
	Stream              bool          `json:"stream"`
}

type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func translateRemote(ctx context.Context, stdout io.Writer, text string, cfg Config) error {
	timeout := 45 * time.Second
	if cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}

	client := &http.Client{Timeout: timeout}

	body := chatRequest{
		Messages: []chatMessage{
			{
				Role: "system",
				Content: "你是一个翻译器，检测用户的输入，1)如果用户的输入是中文，则将其翻译成英文；2)如果用户的输入是英文，则将其翻译成中文。当用户输入的是英文时，若其中包含极其复杂的句子结构，在翻译完成后，简单的拆解一下其句子结构，一般情况下不需要拆解句子结构 ",
			},
			{Role: "user", Content: text},
		},
		MaxCompletionTokens: 16384,
		Model:               cfg.Model,
		Stream:              cfg.Stream,
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.Endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	keyHeader := strings.TrimSpace(cfg.APIKeyHeader)
	if keyHeader == "" {
		keyHeader = "Authorization"
	}
	scheme := strings.TrimSpace(cfg.AuthScheme)
	if scheme == "" {
		scheme = "Bearer"
	}
	if strings.EqualFold(keyHeader, "authorization") {
		req.Header.Set("Authorization", scheme+" "+cfg.APIKey)
	} else {
		req.Header.Set(keyHeader, cfg.APIKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		msg := strings.TrimSpace(string(b))
		if msg == "" {
			msg = resp.Status
		}
		return fmt.Errorf("remote request failed: %s", msg)
	}

	if !cfg.Stream {
		var full struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}

		dec := json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024))
		if err := dec.Decode(&full); err != nil {
			return err
		}
		if full.Error != nil && strings.TrimSpace(full.Error.Message) != "" {
			return errors.New(full.Error.Message)
		}
		if len(full.Choices) == 0 {
			return errors.New("remote response had no choices")
		}
		out := strings.TrimRight(full.Choices[0].Message.Content, "\n")
		_, _ = fmt.Fprintln(stdout, out)
		return nil
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)

	wroteAny := false
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}

		var chunk chatChunk
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && strings.TrimSpace(chunk.Error.Message) != "" {
			return errors.New(chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}

		delta := chunk.Choices[0].Delta.Content
		if delta != "" {
			_, _ = io.WriteString(stdout, delta)
			wroteAny = true
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if wroteAny {
		_, _ = fmt.Fprintln(stdout)
	}
	return nil
}
