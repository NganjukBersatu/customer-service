package help

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
)

// uploadDir adalah folder penyimpanan gambar. Bisa diatur lewat UPLOAD_DIR di .env.
func uploadDir() string {
	if dir := os.Getenv("UPLOAD_DIR"); dir != "" {
		return dir
	}
	return "uploads"
}

// imageType menentukan jenis gambar dari isi berkas, bukan dari nama atau header kiriman.
func imageType(data []byte) (contentType, ext string, ok bool) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		return "image/jpeg", ".jpg", true
	case "image/png":
		return "image/png", ".png", true
	}
	return "", "", false
}

func saveFile(dir, ext string, data []byte) (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	name := hex.EncodeToString(random) + ext
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o640); err != nil {
		return "", err
	}
	return name, nil
}

func removeFile(dir, name string) {
	_ = os.Remove(filepath.Join(dir, name))
}