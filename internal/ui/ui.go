package ui

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// buildStamp: بصمة النسخة. الملفات اللي جنب البرنامج بتتستخدم بس لو
// بصمتها هي هي، عشان مايحصلش إن واجهة قديمة تشتغل مع برنامج جديد.
const buildStamp = "2026-12-24-night-1"

// diskAssets: مجلد الملفات جنب البرنامج، لو بصمته مطابقة للنسخة اللي شغالة.
func DiskAssets() string {
	root := AssetsRoot()
	if root == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(root, "BUILD"))
	if err != nil || strings.TrimSpace(string(b)) != buildStamp {
		return ""
	}
	return root
}

//go:embed index.html img audio
var assetsFS embed.FS

// assetsRoot: مجلد الملفات الحقيقية جنب البرنامج، لو موجود.
func AssetsRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "assets")
}

// IndexPage: the page from the real files next to the program when they are
// the same build, otherwise the copy inside the binary. Never both: the binary
// carries one copy of everything, at full size.
func IndexPage() string {
	if root := DiskAssets(); root != "" {
		if b, err := os.ReadFile(filepath.Join(root, "index.html")); err == nil && len(b) > 1000 {
			return string(b)
		}
	}
	if b, err := assetsFS.ReadFile("index.html"); err == nil {
		return string(b)
	}
	return "<!doctype html><title>CRAVE</title><p>Missing page."
}

func AudioHandler() http.Handler {
	if root := DiskAssets(); root != "" {
		if st, err := os.Stat(filepath.Join(root, "audio")); err == nil && st.IsDir() {
			return http.FileServer(http.Dir(filepath.Join(root, "audio")))
		}
	}
	sub, err := fs.Sub(assetsFS, "audio")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.FileServer(http.FS(sub))
}

func ImgHandler() http.Handler {
	if root := DiskAssets(); root != "" {
		if st, err := os.Stat(filepath.Join(root, "img")); err == nil && st.IsDir() {
			return http.FileServer(http.Dir(filepath.Join(root, "img")))
		}
	}
	sub, err := fs.Sub(assetsFS, "img")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.FileServer(http.FS(sub))
}

// dumpAssets: بيكتب الملفات والمجلدات الحقيقية جنب البرنامج وقت التسطيب.
func DumpAssets(dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dest, "BUILD"), []byte(buildStamp+"\n"), 0o644); err != nil {
		return err
	}
	return fs.WalkDir(assetsFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		out := filepath.Join(dest, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		b, err := assetsFS.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, b, 0o644)
	})
}
