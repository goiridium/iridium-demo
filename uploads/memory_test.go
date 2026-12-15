package uploads

import (
	"bytes"
	"errors"
	"io/fs"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/files"
)

func uploadMetadata(t *testing.T, data []byte) []*files.FileMetadata {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("image", "picture.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/upload", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if err := r.ParseMultipartForm(int64(len(data) + 1024)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.MultipartForm.RemoveAll() })
	meta, err := files.ExtractMetadata(r.MultipartForm.File["image"])
	if err != nil {
		t.Fatal(err)
	}
	return meta
}

func TestDraftUploadsRemainPrivateUntilTheirOwnerSaves(t *testing.T) {
	m := NewMemoryStore()
	data := []byte("\x89PNG\r\n\x1a\noriginal-image-bytes")
	id, err := m.Process(t.Context(), uploadMetadata(t, data), "products", "draft-one")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.MoveProcessed(t.Context(), id, "products", "draft-two"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("another draft promoted the upload: %v", err)
	}
	if err := m.Revert(t.Context(), id, "products", "draft-two"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("another draft removed the upload: %v", err)
	}
	other, err := m.ListTempFiles(t.Context(), "products", "draft-two")
	if err != nil || len(other) != 0 {
		t.Fatalf("another draft can see the upload: %v", other)
	}
	r := httptest.NewRequest("GET", "/image", nil)
	if err := m.Load(httptest.NewRecorder(), r, id, "products"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("temporary upload was served: %v", err)
	}
	if err := m.MoveProcessed(t.Context(), id, "products", "draft-one"); err != nil {
		t.Fatal(err)
	}
	stored, err := m.ListStorageFiles(t.Context(), "products")
	if err != nil || stored[id] == nil || stored[id].Name != "picture.png" {
		t.Fatal("saved files must be indexed by the upload ID")
	}
	if err := m.Load(httptest.NewRecorder(), r, id, "users"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("file escaped its resource directory: %v", err)
	}
	w := httptest.NewRecorder()
	if err := m.Load(w, r, id, "products"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(w.Body.Bytes(), data) || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("saved image response is incorrect: %v", w.Result())
	}
	r.Header.Set("Range", "bytes=0-7")
	w = httptest.NewRecorder()
	if err := m.Load(w, r, id, "products"); err != nil {
		t.Fatal(err)
	}
	if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), data[:8]) {
		t.Fatalf("saved image range failed: %d", w.Code)
	}
	if err := m.Delete(t.Context(), id, "products"); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(httptest.NewRecorder(), r, id, "products"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("deleted file is still served: %v", err)
	}
}

func TestUploadLimitsUseActualBytesAndRejectInvalidScopes(t *testing.T) {
	m := NewMemoryStore()
	meta := uploadMetadata(t, bytes.Repeat([]byte("x"), MaxFileBytes+1))
	meta[0].SizeBytes = 1
	if _, err := m.Process(t.Context(), meta, "products", "draft-one"); err == nil {
		t.Fatal("incorrect metadata bypassed the byte limit")
	}
	meta = uploadMetadata(t, []byte("small"))
	for _, directory := range []string{"../products", "/products", "products/../../users", "products\\users"} {
		if _, err := m.Process(t.Context(), meta, directory, "draft-one"); err == nil {
			t.Fatalf("invalid directory was accepted: %q", directory)
		}
	}
	if _, err := m.Process(t.Context(), meta, "products", "../draft"); err == nil {
		t.Fatal("invalid draft namespace was accepted")
	}
}
