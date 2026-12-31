package web

import (
	"net/http"
	"os"
)

// Streamer is implemented by responses that write themselves, such as files that
// must support range requests.
type Streamer interface {
	Stream(w http.ResponseWriter, r *http.Request)
}

// File is a response that serves a file from disk.
type File struct {
	Path        string
	ContentType string
}

// Encode satisfies Encoder. The content is written by Stream.
func (f File) Encode() ([]byte, string, error) {
	return nil, f.ContentType, nil
}

// Stream writes the file. Range requests are supported, which audio players need to
// seek and which Safari needs to play at all.
func (f File) Stream(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open(f.Path)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, "", info.ModTime(), file)
}
