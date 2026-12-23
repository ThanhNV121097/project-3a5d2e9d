package upload

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.RGBA{uint8(x), 0, 0, 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAPictureIsKeptAsWebPUnderANameFromItsBytes(t *testing.T) {
	s := Store{Dir: t.TempDir(), BaseURL: "http://shop-storage.example.com"}
	a, err := s.Save(bytes.NewReader(pngBytes(t, 3, 2)))
	if err != nil {
		t.Fatal(err)
	}
	if !stored.MatchString(a.Name) || a.URL != "http://shop-storage.example.com/"+a.Name {
		t.Fatalf("saved as %+v", a)
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, a.Name))
	if err != nil || http.DetectContentType(b) != "image/webp" {
		t.Fatalf("the file is not WebP (%v)", err)
	}
	again, _ := s.Save(bytes.NewReader(pngBytes(t, 3, 2)))
	other, _ := s.Save(bytes.NewReader(pngBytes(t, 4, 2)))
	if again.Name != a.Name {
		t.Error("the same picture got two names")
	}
	if other.Name == a.Name {
		t.Error("two pictures share one name, so one overwrote the other")
	}
}

func TestALargePictureIsResizedAndNeverEnlarged(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	big, err := s.Save(bytes.NewReader(jpegBytes(t, 3000, 1500)))
	if err != nil {
		t.Fatal(err)
	}
	if big.Width != MaxSide || big.Height != 1000 {
		t.Errorf("3000×1500 kept at %d×%d, want %d×1000", big.Width, big.Height, MaxSide)
	}
	small, _ := s.Save(bytes.NewReader(jpegBytes(t, 300, 200)))
	if small.Width != 300 || small.Height != 200 {
		t.Errorf("300×200 kept at %d×%d", small.Width, small.Height)
	}
	if !strings.HasPrefix(small.URL, "/api/v1/files/") {
		t.Errorf("with no storage host the URL is %q, want the backend's own /api/v1/files/", small.URL)
	}
}

func TestWhatIsNotAPictureIsRefused(t *testing.T) {
	_, err := Store{Dir: t.TempDir()}.Save(strings.NewReader("<html><script>alert(1)</script></html>"))
	if !errors.Is(err, ErrType) || Status(err) != http.StatusUnsupportedMediaType {
		t.Fatalf("got %v", err)
	}
}

func TestAFileOverTheCapIsRefused(t *testing.T) {
	big := append(pngBytes(t, 1, 1), make([]byte, MaxBytes)...)
	_, err := Store{Dir: t.TempDir()}.Save(bytes.NewReader(big))
	if !errors.Is(err, ErrTooLarge) || Status(err) != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %v", err)
	}
}

func TestTheSentNameIsNeverUsedAndFilesServesOnlyWhatWasKept(t *testing.T) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("picture", "../../index.html")
	_, _ = part.Write(pngBytes(t, 4, 4))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/uploads", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	s := Store{Dir: t.TempDir()}
	saved, err := s.FromRequest(httptest.NewRecorder(), req, "picture")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(saved.Name, "index") {
		t.Fatalf("kept the browser's name: %q", saved.Name)
	}
	for path, want := range map[string]int{
		"/v1/files/" + saved.Name: http.StatusOK,
		"/v1/files/..%2Fsecret":   http.StatusNotFound,
		"/v1/files/notes.txt":     http.StatusNotFound,
	} {
		rec := httptest.NewRecorder()
		s.Files().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
	}
}
