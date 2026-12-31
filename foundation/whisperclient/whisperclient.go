// Package whisperclient calls a whisper.cpp server to turn speech into text.
package whisperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Minute

// blankAudio is what the model writes when it hears nothing.
const blankAudio = "[BLANK_AUDIO]"

// Config configures a Client.
type Config struct {
	BaseURL  string        // e.g. http://whisper:8080 (required)
	Language string        // spoken language, or "auto"
	Timeout  time.Duration // per recording; default 30m
}

// Client talks to a whisper.cpp server.
type Client struct {
	baseURL  string
	language string
	hc       *http.Client
}

// New constructs a Client.
func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	return &Client{
		baseURL:  strings.TrimRight(cfg.BaseURL, "/"),
		language: cfg.Language,
		hc:       &http.Client{Timeout: cfg.Timeout},
	}
}

// Transcribe sends a 16 kHz WAV file and returns the text. The text is empty when
// there is no speech in it.
func (c *Client) Transcribe(ctx context.Context, wavPath string) (string, error) {
	file, err := os.Open(wavPath)
	if err != nil {
		return "", fmt.Errorf("whisperclient: %w", err)
	}
	defer file.Close()

	// Stream the file so a long recording is not held in memory.
	pr, pw := io.Pipe()
	defer pr.Close()
	mw := multipart.NewWriter(pw)
	go func() {
		pw.CloseWithError(c.writeForm(mw, file))
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/inference", pr)
	if err != nil {
		return "", fmt.Errorf("whisperclient: create request: %w", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("whisperclient: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("whisperclient: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("whisperclient: unexpected status %d: %s", resp.StatusCode, body)
	}

	// The server answers 200 for failures too, so look for the text itself.
	var result struct {
		Text  *string `json:"text"`
		Error string  `json:"error"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("whisperclient: decode response: %w", err)
	}
	if result.Error != "" {
		return "", fmt.Errorf("whisperclient: %s", result.Error)
	}
	if result.Text == nil {
		return "", errors.New("whisperclient: response has no text")
	}

	return clean(*result.Text), nil
}

func (c *Client) writeForm(mw *multipart.Writer, file *os.File) error {
	// The server keeps settings between requests, so send every one that matters.
	fields := [][2]string{
		{"response_format", "json"},
		{"temperature", "0.0"},
		{"temperature_inc", "0.2"},
	}
	if c.language != "" {
		fields = append(fields, [2]string{"language", c.language})
	}
	for _, f := range fields {
		if err := mw.WriteField(f[0], f[1]); err != nil {
			return err
		}
	}

	part, err := mw.CreateFormFile("file", filepath.Base(file.Name()))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file); err != nil {
		return err
	}
	return mw.Close()
}

// clean joins the lines the server writes, one per segment, into running text.
func clean(text string) string {
	text = strings.ReplaceAll(text, blankAudio, " ")
	return strings.Join(strings.Fields(text), " ")
}
