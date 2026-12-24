// Package store is how anything is kept between runs: one JSON file per thing,
// written atomically, in the user's config folder. It knows nothing about cards
// or the night; it takes a value and a name.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Dir is the folder everything is kept in, or "" when there is nowhere to write.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "Crave")
}

// Save writes v as JSON under name. It writes a temporary file first and then
// renames it, so a crash mid-write never leaves half a file behind.
func Save(dir, name string, v any) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".new")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

// Load reads name into v. It returns false when there is nothing saved yet,
// which is the normal state on a first run.
func Load(dir, name string, v any) bool {
	if dir == "" {
		return false
	}
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return false
	}
	return json.Unmarshal(b, v) == nil
}
