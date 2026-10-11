package uploads

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/core/files"
)

const MaxFileBytes = 5 << 20
const MaxStoreBytes = 64 << 20

type storedFile struct {
	files.FileReadData
	data      []byte
	directory string
	owner     string
	saved     bool
	created   time.Time
}

// MemoryStore keeps draft-owned uploads and saved files for the worker's lifetime.
type MemoryStore struct {
	mu    sync.Mutex
	files map[string]*storedFile
	bytes int
}

var _ files.FilePondDriver = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore { return &MemoryStore{files: make(map[string]*storedFile)} }

func validDirectory(s string) bool {
	return !strings.ContainsAny(s, "\\\x00") && !strings.HasPrefix(s, "/") && (s == "" || (path.Clean(s) == s && s != "." && s != ".." && !strings.HasPrefix(s, "../")))
}

func validOwner(s string) bool {
	return s != "" && len(s) <= 128 && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00")
}

func (m *MemoryStore) Process(meta []*files.FileMetadata, directory string) (string, error) {
	return m.process(meta, directory, "")
}

func (m *MemoryStore) ProcessForOwner(meta []*files.FileMetadata, directory, owner string) (string, error) {
	if !validOwner(owner) {
		return "", errors.New("invalid upload draft")
	}
	return m.process(meta, directory, owner)
}

func (m *MemoryStore) process(meta []*files.FileMetadata, directory, owner string) (string, error) {
	if !validDirectory(directory) || len(meta) != 1 || meta[0] == nil || meta[0].FileHeader == nil {
		return "", errors.New("invalid upload")
	}
	f, err := meta[0].FileHeader.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxFileBytes {
		return "", errors.New("files must be 5 MiB or smaller")
	}
	name := path.Base(strings.ReplaceAll(meta[0].FilenameUnsafe, "\\", "/"))
	if name == "." || name == "/" || len(name) > 200 || strings.ContainsAny(name, "\x00\r\n") {
		return "", errors.New("invalid filename")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireDrafts()
	if m.bytes+len(data) > MaxStoreBytes {
		return "", errors.New("demo file storage is full; restart the demo to reset it")
	}
	id := uuid.NewString()
	m.files[id] = &storedFile{FileReadData: files.FileReadData{Name: name, Size: int64(len(data)), MIME: http.DetectContentType(data), Extension: path.Ext(name)}, data: data, directory: directory, owner: owner, created: time.Now()}
	m.bytes += len(data)
	return id, nil
}

func (m *MemoryStore) expireDrafts() {
	for id, f := range m.files {
		if !f.saved && time.Since(f.created) > 30*time.Minute {
			m.remove(id)
		}
	}
}

func (m *MemoryStore) MoveProcessed(id, directory string) error {
	return m.move(id, directory, "")
}

func (m *MemoryStore) MoveProcessedForOwner(id, directory, owner string) error {
	if !validOwner(owner) {
		return fs.ErrPermission
	}
	return m.move(id, directory, owner)
}

func (m *MemoryStore) move(id, directory, owner string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if !validDirectory(directory) || f == nil || f.directory != directory {
		return fs.ErrNotExist
	}
	if f.saved {
		return nil
	}
	if f.owner != owner {
		return fs.ErrPermission
	}
	f.saved = true
	return nil
}

func (m *MemoryStore) Revert(id, directory string) error { return m.revert(id, directory, "") }

func (m *MemoryStore) RevertForOwner(id, directory, owner string) error {
	if !validOwner(owner) {
		return fs.ErrPermission
	}
	return m.revert(id, directory, owner)
}

func (m *MemoryStore) revert(id, directory, owner string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || f.directory != directory {
		return fs.ErrNotExist
	}
	if f.saved || f.owner != owner {
		return fs.ErrPermission
	}
	m.remove(id)
	return nil
}

func (m *MemoryStore) remove(id string) {
	m.bytes -= len(m.files[id].data)
	delete(m.files, id)
}

func (m *MemoryStore) Delete(id, directory string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || !f.saved || f.directory != directory {
		return fs.ErrNotExist
	}
	m.remove(id)
	return nil
}

func (m *MemoryStore) Load(w http.ResponseWriter, r *http.Request, id, directory string) error {
	m.mu.Lock()
	f := m.files[id]
	if f == nil || !f.saved || f.directory != directory {
		m.mu.Unlock()
		return fs.ErrNotExist
	}
	copy := *f
	m.mu.Unlock()
	w.Header().Set("Content-Type", copy.MIME)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	disposition := "attachment"
	if copy.MIME == "image/png" || copy.MIME == "image/jpeg" || copy.MIME == "image/webp" {
		disposition = "inline"
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": copy.Name}))
	http.ServeContent(w, r, copy.Name, copy.created, bytes.NewReader(copy.data))
	return nil
}

func (m *MemoryStore) FindFileByUUID(id string, directories ...string) (string, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || !f.saved {
		return "", "", fs.ErrNotExist
	}
	if len(directories) > 0 {
		found := false
		for _, d := range directories {
			found = found || d == f.directory
		}
		if !found {
			return "", "", fs.ErrNotExist
		}
	}
	return path.Join(f.directory, id+files.UUID_DELIMITER+f.Name), f.Name, nil
}

func (m *MemoryStore) list(directory, owner string, saved bool) map[string]*files.FileReadData {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireDrafts()
	result := make(map[string]*files.FileReadData)
	for id, f := range m.files {
		if f.directory == directory && f.saved == saved && (saved || f.owner == owner) {
			metadata := f.FileReadData
			result[id] = &metadata
		}
	}
	return result
}

func (m *MemoryStore) ListStorageFiles(directory string) (map[string]*files.FileReadData, error) {
	return m.list(directory, "", true), nil
}
func (m *MemoryStore) ListTempFiles(directory string) (map[string]*files.FileReadData, error) {
	return m.list(directory, "", false), nil
}
func (m *MemoryStore) ListTempFilesForOwner(directory, owner string) (map[string]*files.FileReadData, error) {
	if !validOwner(owner) {
		return nil, fs.ErrPermission
	}
	return m.list(directory, owner, false), nil
}
func (m *MemoryStore) CountStorageFiles(directory string) (int, error) {
	return len(m.list(directory, "", true)), nil
}
func (m *MemoryStore) CountTmpFiles(directory string) (int, error) {
	return len(m.list(directory, "", false)), nil
}

// ReadDraft returns a temporary upload owned by one form draft, so a form can
// read a file before it is saved.
func (m *MemoryStore) ReadDraft(id, directory, owner string) ([]byte, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || f.saved || f.directory != directory || f.owner != owner || !validOwner(owner) {
		return nil, "", fs.ErrNotExist
	}
	return bytes.Clone(f.data), f.Name, nil
}

// ReadSaved returns a saved upload's bytes.
func (m *MemoryStore) ReadSaved(id, directory string) ([]byte, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.files[id]
	if f == nil || !f.saved || f.directory != directory {
		return nil, "", fs.ErrNotExist
	}
	return bytes.Clone(f.data), f.Name, nil
}
