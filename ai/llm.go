package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// LLM talks to any OpenAI-compatible chat endpoint: mlx_lm.server, mlx-openai-server,
// Ollama (/v1), LM Studio, llama.cpp server, LiteRT-LM. Nothing leaves your machine
// unless you point GYM_LLM_URL somewhere else.
type LLM struct {
	BaseURL     string // e.g. http://localhost:8080/v1
	Model       string
	APIKey      string
	Temperature float64
	HTTP        *http.Client
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Settings saved from the panel's Setup screen (progress/settings.json). Environment
// variables win when set.
type Settings struct {
	URL   string `json:"url"`
	Model string `json:"model"`
}

func loadSettings() Settings {
	var s Settings
	for _, p := range []string{"progress/settings.json", "../progress/settings.json"} {
		if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &s) == nil {
			break
		}
	}
	return s
}

func newLLMFromEnv() *LLM {
	st := loadSettings()
	return &LLM{
		BaseURL:     envOr("GYM_LLM_URL", firstNonEmpty(st.URL, "http://localhost:8080/v1")),
		Model:       envOr("GYM_LLM_MODEL", firstNonEmpty(st.Model, "local")),
		APIKey:      envOr("GYM_LLM_KEY", "local"),
		Temperature: 0.4,
		HTTP:        &http.Client{Timeout: 10 * time.Minute},
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// Chat sends the conversation. If out is non-nil the reply streams to it as it arrives.
func (l *LLM) Chat(msgs []Message, temperature float64, maxTokens int, out io.Writer) (string, error) {
	body, _ := json.Marshal(chatRequest{Model: l.Model, Messages: msgs, Temperature: temperature,
		Stream: out != nil, MaxTokens: maxTokens})
	req, err := http.NewRequest("POST", strings.TrimRight(l.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+l.APIKey)
	resp, err := l.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("can't reach the model at %s (%v). Is your local server running? See docs/LOCAL_AI.md", l.BaseURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return "", fmt.Errorf("model server returned %d: %s", resp.StatusCode, b)
	}
	if out == nil || !strings.Contains(resp.Header.Get("Content-Type"), "event-stream") {
		var r struct {
			Choices []struct {
				Message Message `json:"message"`
			} `json:"choices"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
			return "", fmt.Errorf("unreadable reply from model server: %v", err)
		}
		if len(r.Choices) == 0 {
			return "", fmt.Errorf("model server returned no choices")
		}
		text := stripThinking(r.Choices[0].Message.Content)
		if out != nil {
			fmt.Fprint(out, text)
		}
		return text, nil
	}
	// Server-sent events. Hide <think> blocks from the candidate while streaming.
	var full strings.Builder
	filter := &thinkFilter{w: out}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil || len(chunk.Choices) == 0 {
			continue
		}
		piece := chunk.Choices[0].Delta.Content
		full.WriteString(piece)
		filter.Write(piece)
	}
	filter.Flush()
	return stripThinking(full.String()), sc.Err()
}

var thinkRe = regexp.MustCompile(`(?s)<think>.*?</think>`)

func stripThinking(s string) string {
	s = thinkRe.ReplaceAllString(s, "")
	if i := strings.Index(s, "<think>"); i >= 0 { // unterminated
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// thinkFilter suppresses <think>...</think> while streaming.
type thinkFilter struct {
	w      io.Writer
	buf    string
	inside bool
}

func (f *thinkFilter) Write(s string) {
	f.buf += s
	for {
		if f.inside {
			i := strings.Index(f.buf, "</think>")
			if i < 0 {
				if len(f.buf) > 16 {
					f.buf = f.buf[len(f.buf)-16:]
				}
				return
			}
			f.buf, f.inside = f.buf[i+len("</think>"):], false
			continue
		}
		if i := strings.Index(f.buf, "<think>"); i >= 0 {
			fmt.Fprint(f.w, f.buf[:i])
			f.buf, f.inside = f.buf[i+len("<think>"):], true
			continue
		}
		hold := 0 // hold back a possible partial "<think>" split across chunks
		for k := 1; k < len("<think>") && k <= len(f.buf); k++ {
			if strings.HasSuffix(f.buf, "<think>"[:k]) {
				hold = k
			}
		}
		fmt.Fprint(f.w, f.buf[:len(f.buf)-hold])
		f.buf = f.buf[len(f.buf)-hold:]
		return
	}
}

func (f *thinkFilter) Flush() {
	if !f.inside {
		fmt.Fprint(f.w, f.buf)
	}
	f.buf = ""
}
