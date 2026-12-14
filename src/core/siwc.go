package core

import (
	"errors"
	"os"
	"runtime"
	"time"
)

// SIWC holds the ChatGPT sign-in and pending registration in siwc.json.
type SIWC struct {
	OpenAIClientID        string    `json:"openai-client-id,omitempty"`
	IDTokenHint           string    `json:"id-token-hint,omitempty"`
	PendingOpenAIClientID string    `json:"pending-openai-client-id,omitempty"`
	HostID                string    `json:"host-id,omitempty"`
	Subject               string    `json:"subject,omitempty"`
	Email                 string    `json:"email,omitempty"`
	AccessToken           string    `json:"access-token,omitempty"`
	RefreshToken          string    `json:"refresh-token,omitempty"`
	Scope                 string    `json:"scope,omitempty"`
	ExpiresAt             time.Time `json:"expires-at,omitzero"`
}

var siwc SIWC
var is_siwc_loaded bool

// A copied credentials file can have broader permissions than one GoCode created.
func readSIWC(account *SIWC) error {
	path, err := GetOrInitConfig("siwc.json")
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("siwc.json must be a regular file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		if err := os.Chmod(path, 0600); err != nil {
			return err
		}
	}
	return readJSON(path, account)
}

func LoadSIWC() error {
	var account SIWC
	err := readSIWC(&account)
	if errors.Is(err, os.ErrNotExist) && !is_settings_loaded {
		// A caller can start sign-in before the app has loaded settings.
		if err := LoadSettings(); err != nil {
			return err
		}
		err = readSIWC(&account)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	siwc = account
	is_siwc_loaded = true
	return nil
}

func GetSIWC() (SIWC, error) {
	if !is_siwc_loaded {
		if err := LoadSIWC(); err != nil {
			return SIWC{}, err
		}
	}
	return siwc, nil
}

func SaveSIWC(account SIWC) error {
	if err := writeJSON("siwc.json", account); err != nil {
		return err
	}
	siwc = account
	is_siwc_loaded = true
	return nil
}
