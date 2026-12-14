package core

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
)

// GetOrInitConfig creates the GoCode config directory and returns the file path.
func GetOrInitConfig(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "gocode")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func readJSON(path string, value any, options ...json.Options) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, value, options...); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Write in the same directory so a failed write leaves the old file intact.
func writeJSON(name string, value any, options ...json.Options) error {
	path, err := GetOrInitConfig(name)
	if err != nil {
		return err
	}
	content, err := json.Marshal(value, options...)
	if err != nil {
		return err
	}
	// CreateTemp creates an owner-only file (0600 on Unix).
	file, err := os.CreateTemp(filepath.Dir(path), "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, write_err := file.Write(content)
	close_err := file.Close()
	if write_err != nil {
		return write_err
	}
	if close_err != nil {
		return close_err
	}
	return os.Rename(file.Name(), path)
}
