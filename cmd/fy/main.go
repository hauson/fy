package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"fy/internal/fy"
)

const (
    defaultModel = "gpt-5.2"
)

func main() {
	var (
		noStream = flag.Bool("no-stream", false, "disable streaming output (remote mode)")
		timeout  = flag.Duration("timeout", 45*time.Second, "HTTP timeout for remote mode")
	)
	flag.Usage = func() {
		_, _ = fmt.Fprintln(os.Stderr, "Usage: fy [--no-stream] [--timeout=45s] <text...>")
		_, _ = fmt.Fprintln(os.Stderr, "   or: fy [--no-stream] [--timeout=45s]    # read from stdin")
		_, _ = fmt.Fprintln(os.Stderr, "")
		_, _ = fmt.Fprintln(os.Stderr, "Examples:")
		_, _ = fmt.Fprintln(os.Stderr, "  fy hello,world     -> 你好，世界")
		_, _ = fmt.Fprintln(os.Stderr, "  fy 你好，世界        -> hello, world")
		_, _ = fmt.Fprintln(os.Stderr, "  echo \"hello,world\" | fy")
		_, _ = fmt.Fprintln(os.Stderr, "  fy <<EOF\n  hello,world\n  EOF")
		_, _ = fmt.Fprintln(os.Stderr, "")
		_, _ = fmt.Fprintln(os.Stderr, "Remote mode is built-in (config is hardcoded from plan.md).")
	}
	flag.Parse()

	text, err := readInput(flag.Args())
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "fy: error:", err)
		os.Exit(2)
	}

	endpoint := strings.TrimSpace(os.Getenv("OPENAI_LLM_URL"))
	token := strings.TrimSpace(os.Getenv("OPENAI_LLM_TOKEN"))
	model := strings.TrimSpace(os.Getenv("OPENAI_LLM_MODEL"))
	if model == "" {
		model = defaultModel
	}
	if endpoint == "" {
		_, _ = fmt.Fprintln(os.Stderr, "fy: missing env OPENAI_LLM_URL")
		os.Exit(2)
	}
	if token == "" {
		_, _ = fmt.Fprintln(os.Stderr, "fy: missing env OPENAI_LLM_TOKEN")
		os.Exit(2)
	}

	cfg := fy.Config{
		Endpoint:     endpoint,
		APIKey:       token,
		APIKeyHeader: "Authorization",
		AuthScheme:   "Bearer",
		Model:        model,
		Stream:       !*noStream,
		Timeout:      *timeout,
	}

	_, _ = fmt.Fprintln(os.Stderr, "fy: running")
	ctx := context.Background()
	if err := fy.Run(ctx, os.Stdout, text, cfg); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "fy: error:", err)
		os.Exit(1)
	}
	_, _ = fmt.Fprintln(os.Stderr, "fy: done")
}

func readInput(args []string) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}

	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		flag.Usage()
		return "", fmt.Errorf("missing input (pass text args or pipe/heredoc into stdin)")
	}

	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
