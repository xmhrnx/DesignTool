// Package prefs keeps small per-user state on disk: recent files and
// the autosave copy.
package prefs

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
)

// maxRecent is how many recent files are remembered.
const maxRecent = 10

// Dir returns the app's config directory, creating it.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "designtool")
	return dir, os.MkdirAll(dir, 0o755)
}

// AutosavePath is where unsaved work is copied.
func AutosavePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autosave.dtool"), nil
}

// Recent returns the recent files, newest first, that still exist.
func Recent() []string {
	dir, err := Dir()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "recent.json"))
	if err != nil {
		return nil
	}
	var list []string
	if json.Unmarshal(data, &list) != nil {
		return nil
	}
	out := list[:0]
	for _, p := range list {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// AddRecent puts path first in the recent files.
func AddRecent(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	list := []string{abs}
	for _, p := range Recent() {
		if p != abs && len(list) < maxRecent {
			list = append(list, p)
		}
	}
	dir, err := Dir()
	if err != nil {
		return err
	}
	data, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "recent.json"), data, 0o644)
}

// Name returns the user's display name: the one saved, else the
// account's name.
func Name() string {
	if dir, err := Dir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, "name")); err == nil && len(data) > 0 {
			return string(data)
		}
	}
	if u, err := user.Current(); err == nil {
		if u.Name != "" {
			return u.Name
		}
		return u.Username
	}
	return "Designer"
}

// SetName saves the user's display name.
func SetName(name string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "name"), []byte(name), 0o644)
}

// Theme modes the user can pick.
const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Theme returns the chosen theme mode, ThemeSystem by default.
func Theme() string {
	if dir, err := Dir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, "theme")); err == nil {
			switch t := string(data); t {
			case ThemeLight, ThemeDark:
				return t
			}
		}
	}
	return ThemeSystem
}

// SetTheme saves the theme mode.
func SetTheme(mode string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "theme"), []byte(mode), 0o644)
}
