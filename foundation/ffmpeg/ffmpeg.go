// Package ffmpeg converts audio by calling the ffmpeg command line tool.
package ffmpeg

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrUnreadable is returned when ffmpeg ran but could not decode the input.
var ErrUnreadable = errors.New("ffmpeg: cannot read audio")

// Converter runs ffmpeg.
type Converter struct {
	bin string
}

// New constructs a Converter that uses the ffmpeg found on the PATH.
func New() *Converter {
	return &Converter{bin: "ffmpeg"}
}

// ToWAV writes a 16 kHz mono WAV file, the format speech models expect.
func (c *Converter) ToWAV(ctx context.Context, src string, dst string) error {
	return c.run(ctx, src, "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", "-f", "wav", dst)
}

// ToPlayback writes a small MP3 file that every browser can play and seek in.
func (c *Converter) ToPlayback(ctx context.Context, src string, dst string) error {
	return c.run(ctx, src, "-ac", "1", "-c:a", "libmp3lame", "-b:a", "64k", "-f", "mp3", dst)
}

func (c *Converter) run(ctx context.Context, src string, args ...string) error {
	full := append([]string{"-nostdin", "-v", "error", "-y", "-i", "file:" + src, "-vn", "-map_metadata", "-1"}, args...)

	out, err := exec.CommandContext(ctx, c.bin, full...).CombinedOutput()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return fmt.Errorf("%w: %s", ErrUnreadable, strings.TrimSpace(string(out)))
	}
	return fmt.Errorf("ffmpeg: %w", err)
}
