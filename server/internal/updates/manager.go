package updates

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type ReleaseInfo struct {
	Version           string    `json:"version"`
	Notes             string    `json:"notes,omitempty"`
	FileSize          int64     `json:"file_size,omitempty"`
	HasAPK            bool      `json:"has_apk"`
	APKPath           string    `json:"apk_path,omitempty"`
	RedirectServerURL string    `json:"redirect_server_url,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}

type Manager struct {
	mu       sync.RWMutex
	dir      string
	metaPath string
	apkPath  string
	current  ReleaseInfo
}

func NewManager(dir string) *Manager {
	m := &Manager{
		dir:      dir,
		metaPath: filepath.Join(dir, "version.json"),
		apkPath:  filepath.Join(dir, "FindNodus.apk"),
	}
	m.load()
	return m
}

func (m *Manager) load() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if b, err := os.ReadFile(m.metaPath); err == nil {
		_ = json.Unmarshal(b, &m.current)
	}
	if st, err := os.Stat(m.apkPath); err == nil && !st.IsDir() {
		m.current.HasAPK = true
		m.current.FileSize = st.Size()
		m.current.APKPath = "/updates/FindNodus.apk"
	} else {
		m.current.HasAPK = false
	}
}

func (m *Manager) Current() ReleaseInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

func (m *Manager) HandleVersion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(m.Current())
}

func (m *Manager) HandleDownloadAPK(w http.ResponseWriter, r *http.Request) {
	m.mu.RLock()
	has := m.current.HasAPK
	apkPath := m.apkPath
	m.mu.RUnlock()

	if !has {
		http.Error(w, "APK ещё не загружен на сервер", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", `attachment; filename="FindNodus.apk"`)
	http.ServeFile(w, r, apkPath)
}

func (m *Manager) HandleUploadAPK(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Используйте POST"})
		return
	}

	// Limit upload to 150 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 150<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Не удалось прочитать файл: " + err.Error()})
		return
	}

	version := strings.TrimSpace(r.FormValue("version"))
	if version == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Укажите номер версии (например, 1.0.2)"})
		return
	}
	notes := strings.TrimSpace(r.FormValue("notes"))

	file, _, err := r.FormFile("apk")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Выберите .apk файл для загрузки"})
		return
	}
	defer file.Close()

	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка создания папки updates"})
		return
	}

	tmpPath := m.apkPath + ".tmp"
	dst, err := os.Create(tmpPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка записи файла"})
		return
	}
	written, copyErr := io.Copy(dst, file)
	_ = dst.Close()
	if copyErr != nil || written == 0 {
		_ = os.Remove(tmpPath)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Не удалось сохранить APK"})
		return
	}

	m.mu.Lock()
	_ = os.Remove(m.apkPath)
	if err := os.Rename(tmpPath, m.apkPath); err != nil {
		m.mu.Unlock()
		_ = os.Remove(tmpPath)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка замены APK"})
		return
	}
	info := ReleaseInfo{
		Version:           version,
		Notes:             notes,
		FileSize:          written,
		HasAPK:            true,
		APKPath:           "/updates/FindNodus.apk",
		RedirectServerURL: m.current.RedirectServerURL,
		UpdatedAt:         time.Now().UTC(),
	}
	m.current = info
	if b, err := json.MarshalIndent(info, "", "  "); err == nil {
		_ = os.WriteFile(m.metaPath, b, 0o644)
	}
	m.mu.Unlock()

	_ = json.NewEncoder(w).Encode(info)
}

func (m *Manager) HandleSetRedirect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Используйте POST"})
		return
	}
	var body struct {
		RedirectServerURL string `json:"redirect_server_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Неверный формат JSON"})
		return
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка папки data/updates"})
		return
	}
	m.mu.Lock()
	m.current.RedirectServerURL = strings.TrimSpace(body.RedirectServerURL)
	if b, err := json.MarshalIndent(m.current, "", "  "); err == nil {
		_ = os.WriteFile(m.metaPath, b, 0o644)
	}
	info := m.current
	m.mu.Unlock()
	_ = json.NewEncoder(w).Encode(info)
}
