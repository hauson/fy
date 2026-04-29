package fy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

type Config struct {
	Endpoint     string
	APIKey       string
	APIKeyHeader string // default: "Authorization"
	AuthScheme   string // default: "Bearer"
	Model        string
	Stream       bool
	Timeout      time.Duration
}

func Run(ctx context.Context, stdout io.Writer, text string, cfg Config) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("empty input")
	}

	if mapped, ok := localTranslate(text); ok {
		_, _ = fmt.Fprintln(stdout, mapped)
		return nil
	}

	if cfg.Endpoint == "" || cfg.APIKey == "" {
		return errors.New("no local mapping; set FY_ENDPOINT and FY_API_KEY for remote translation")
	}

	return translateRemote(ctx, stdout, text, cfg)
}

func localTranslate(text string) (string, bool) {
	n := normalize(text)

	switch n {
	case "hello,world":
		return "你好，世界", true
	case "你好,世界":
		return "hello, world", true
	default:
		return "", false
	}
}

func normalize(text string) string {
	s := strings.TrimSpace(text)
	s = strings.ReplaceAll(s, "，", ",")
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, ", ", ",")
	s = strings.ReplaceAll(s, " ,", ",")
	return s
}
