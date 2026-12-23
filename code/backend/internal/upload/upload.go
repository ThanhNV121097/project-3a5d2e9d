// Package upload keeps a picture somebody sends: only a real JPEG, PNG or
// WebP of at most MaxBytes, resized to MaxSide and written as WebP under a
// name made from its own bytes, and answered with the URL it is served at.
//
// The name the browser sent is never used. Two owners uploading "IMG_0001.jpg"
// would otherwise overwrite each other's picture, and a name like
// "../../x.html" is a path, not a name.
package upload

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // decoders for what may be sent
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gen2brain/webp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// MaxBytes is the largest file accepted: a phone's photograph fits, a
	// video renamed .jpg does not.
	MaxBytes = 5 << 20
	// MaxSide is the longest side a picture is kept at: a full-width band on
	// a 2× screen, and no larger. A smaller picture is never enlarged.
	MaxSide = 2000
	// Quality is WebP's lossy quality: about half a JPEG's bytes, no
	// difference a visitor can see.
	Quality = 80
	// maxPixels refuses a picture whose header claims more than this before
	// it is decoded: a few KB of PNG can say 60000×60000.
	maxPixels = 40_000_000
)

var (
	// ErrTooLarge is a file over MaxBytes, or a picture over maxPixels.
	ErrTooLarge = fmt.Errorf("the picture is over %d MB", MaxBytes>>20)
	// ErrType is a file whose bytes are not a JPEG, PNG or WebP, whatever it is called.
	ErrType = errors.New("only JPEG, PNG and WebP pictures are accepted")
)

// Saved is a picture that was kept.
type Saved struct {
	Name   string `json:"name"` // sha256 of the WebP bytes + ".webp"
	URL    string `json:"url"`  // where a browser loads it: what a record stores
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Size   int    `json:"size"`
}

// Store is where pictures are written and the address they are served from.
type Store struct {
	// Dir is the folder the files are written to (UPLOAD_DIR).
	Dir string
	// BaseURL is the storage host the deployment serves Dir from
	// (STORAGE_URL, e.g. http://shop-storage.example.com). Empty, the backend
	// serves them itself through Files at /api/v1/files.
	BaseURL string
}

// FromEnv is the Store the deployment configures: UPLOAD_DIR (data/uploads
// when unset) and STORAGE_URL.
func FromEnv() Store {
	dir := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if dir == "" {
		dir = filepath.Join("data", "uploads")
	}
	return Store{Dir: dir, BaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("STORAGE_URL")), "/")}
}

// URL is where the picture called name is loaded from.
func (s Store) URL(name string) string {
	if s.BaseURL == "" {
		return "/api/v1/files/" + name
	}
	return s.BaseURL + "/" + name
}

// Prepare reads one picture and makes the WebP that is kept: type read from
// the bytes, resized, re-encoded. Nothing is written.
func Prepare(r io.Reader) ([]byte, Saved, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, Saved{}, err
	}
	if len(raw) > MaxBytes {
		return nil, Saved{}, ErrTooLarge
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, Saved{}, ErrType
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, Saved{}, ErrType
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return nil, Saved{}, ErrTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, Saved{}, ErrType
	}
	img = fit(img, MaxSide)
	var out bytes.Buffer
	if err := webp.Encode(&out, img, webp.Options{Quality: Quality, Method: 4}); err != nil {
		return nil, Saved{}, fmt.Errorf("encode webp: %w", err)
	}
	sum := sha256.Sum256(out.Bytes())
	b := img.Bounds()
	return out.Bytes(), Saved{
		Name: hex.EncodeToString(sum[:16]) + ".webp", Width: b.Dx(), Height: b.Dy(), Size: out.Len(),
	}, nil
}

// fit scales img so its longer side is at most side; never enlarges.
func fit(img image.Image, side int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	long := max(w, h)
	if long <= side {
		return img
	}
	dst := image.NewNRGBA(image.Rect(0, 0, max(1, w*side/long), max(1, h*side/long)))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// Save keeps the picture. The same picture sent twice is one file.
func (s Store) Save(r io.Reader) (Saved, error) {
	data, saved, err := Prepare(r)
	if err != nil {
		return Saved{}, err
	}
	saved.URL = s.URL(saved.Name)
	if err := os.MkdirAll(s.Dir, 0o750); err != nil {
		return Saved{}, err
	}
	path := filepath.Join(s.Dir, saved.Name)
	if _, err := os.Stat(path); err == nil {
		return saved, nil
	}
	// Written beside its place and renamed, so a reader never sees half a file.
	tmp, err := os.CreateTemp(s.Dir, ".upload-*")
	if err != nil {
		return Saved{}, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return Saved{}, err
	}
	if err := tmp.Close(); err != nil {
		return Saved{}, err
	}
	// Readable by the storage host's server, which runs as another user.
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return Saved{}, err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return Saved{}, err
	}
	return saved, nil
}

// FromRequest keeps the picture in a multipart form's field. The body is
// capped before it is parsed, so an endless upload is refused, not buffered.
func (s Store) FromRequest(w http.ResponseWriter, req *http.Request, field string) (Saved, error) {
	req.Body = http.MaxBytesReader(w, req.Body, MaxBytes+1<<20)
	f, _, err := req.FormFile(field)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return Saved{}, ErrTooLarge
		}
		return Saved{}, err
	}
	defer func() { _ = f.Close() }()
	return s.Save(f)
}

// Status is the HTTP status an upload error answers with.
func Status(err error) int {
	switch {
	case errors.Is(err, ErrTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, ErrType):
		return http.StatusUnsupportedMediaType
	default:
		return http.StatusBadRequest
	}
}

var stored = regexp.MustCompile(`^[0-9a-f]{32}\.webp$`)

// Files serves the kept pictures, for a backend with no storage host (a local
// run). Mount it at /v1/files/; only names this package wrote are served, and
// they never change, so they are cached for a year.
func (s Store) Files() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		if !stored.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Content-Type", "image/webp")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeFile(w, r, filepath.Join(s.Dir, name))
	})
}
