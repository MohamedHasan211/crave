package server

import (
	"crave/internal/game"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Photos: الصور بتتخزن مشفرة على الجهاز، ومفيش نسخة خام على القرص.
type Photo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
}

func (a *App) photoDir() string {
	return filepath.Join(a.dir, "photos")
}

func (a *App) photoKey() ([]byte, error) {
	path := filepath.Join(a.dir, "photo.key")
	if b, err := os.ReadFile(path); err == nil && len(b) == 32 {
		return b, nil
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(a.dir, 0700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, k, 0600); err != nil {
		return nil, err
	}
	return k, nil
}

func (a *App) sealBytes(plain []byte) ([]byte, error) {
	k, err := a.photoKey()
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, plain, nil), nil
}

func (a *App) openBytes(blob []byte) ([]byte, error) {
	k, err := a.photoKey()
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	if len(blob) < g.NonceSize() {
		return nil, errors.New("bad photo")
	}
	nonce, ct := blob[:g.NonceSize()], blob[g.NonceSize():]
	return g.Open(nil, nonce, ct, nil)
}

func (a *App) photosIndexPath() string {
	return filepath.Join(a.dir, "photos.json")
}

func (a *App) loadPhotos() []Photo {
	var ps []Photo
	if a.loadFile("photos.json", &ps) {
		return ps
	}
	return []Photo{}
}

func (a *App) savePhotos(ps []Photo) {
	b, _ := json.Marshal(ps)
	os.MkdirAll(a.dir, 0700)
	os.WriteFile(a.photosIndexPath(), b, 0600)
}

// AddPhoto: بيشفّر الصورة ويكتبها على الجهاز، ويرجّع بياناتها من غير المسار.
func (a *App) AddPhoto(name string, data []byte) (Photo, error) {
	if len(data) == 0 {
		return Photo{}, errors.New("Empty photo")
	}
	if len(data) > 12*1024*1024 {
		return Photo{}, errors.New("Photo too big (12 MB max)")
	}
	blob, err := a.sealBytes(data)
	if err != nil {
		return Photo{}, err
	}
	id := game.NewID()
	if err := os.MkdirAll(a.photoDir(), 0700); err != nil {
		return Photo{}, err
	}
	if err := os.WriteFile(filepath.Join(a.photoDir(), id+".bin"), blob, 0600); err != nil {
		return Photo{}, err
	}
	p := Photo{ID: id, Name: strings.TrimSpace(name), Size: len(data)}
	if p.Name == "" {
		p.Name = "photo"
	}
	a.mu.Lock()
	ps := a.loadPhotos()
	ps = append(ps, p)
	a.savePhotos(ps)
	a.mu.Unlock()
	a.push()
	return p, nil
}

func (a *App) DeletePhoto(id string) error {
	a.mu.Lock()
	ps := a.loadPhotos()
	out := make([]Photo, 0, len(ps))
	found := false
	for _, p := range ps {
		if p.ID == id {
			found = true
			continue
		}
		out = append(out, p)
	}
	if found {
		a.savePhotos(out)
	}
	a.mu.Unlock()
	if !found {
		return errors.New("No such photo")
	}
	os.Remove(filepath.Join(a.photoDir(), id+".bin"))
	a.push()
	return nil
}

func (a *App) ServePhoto(w http.ResponseWriter, r *http.Request, id string) {
	blob, err := os.ReadFile(filepath.Join(a.photoDir(), id+".bin"))
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	plain, err := a.openBytes(blob)
	if err != nil {
		http.Error(w, "cannot open", 500)
		return
	}
	ct := http.DetectContentType(plain)
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(plain)
}

func sortedPhotos(ps []Photo) []Photo {
	sort.Slice(ps, func(i, j int) bool { return ps[i].ID < ps[j].ID })
	return ps
}

func b64decode(s string) ([]byte, error) {
	if i := strings.Index(s, ","); strings.HasPrefix(s, "data:") && i > 0 {
		s = s[i+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}

var _ = io.Discard
