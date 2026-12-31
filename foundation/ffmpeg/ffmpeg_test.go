package ffmpeg_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/casebrophy/planner/foundation/ffmpeg"
)

func TestConvert(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}

	ctx := context.Background()
	dir := t.TempDir()
	src := filepath.Join(dir, "tone")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=duration=2", "-f", "ogg", src).CombinedOutput(); err != nil {
		t.Fatalf("making a test tone: %s: %s", err, out)
	}

	c := ffmpeg.New()

	wav := filepath.Join(dir, "tone.wav")
	if err := c.ToWAV(ctx, src, wav); err != nil {
		t.Fatalf("ToWAV: %s", err)
	}
	info, err := os.Stat(wav)
	if err != nil {
		t.Fatal(err)
	}
	// 2 seconds of 16-bit mono at 16 kHz is 64000 bytes plus a small header.
	if info.Size() < 63000 || info.Size() > 66000 {
		t.Errorf("unexpected WAV size %d", info.Size())
	}

	if err := c.ToPlayback(ctx, src, filepath.Join(dir, "tone.mp3")); err != nil {
		t.Fatalf("ToPlayback: %s", err)
	}

	text := filepath.Join(dir, "text")
	if err := os.WriteFile(text, []byte("not audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.ToWAV(ctx, text, wav); !errors.Is(err, ffmpeg.ErrUnreadable) {
		t.Errorf("expected ErrUnreadable for a text file, got %v", err)
	}
}
