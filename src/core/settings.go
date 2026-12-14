package core

import (
	"errors"
	"os"
)

var settings Settings
var is_settings_loaded bool

// LoadSettings starts from defaults so users can set only the fields they need.
func LoadSettings() error {
	path, err := GetOrInitConfig("settings.json")
	if err != nil {
		return err
	}
	var file struct {
		Settings
		SIWC // Older versions saved sign-in data in settings.json.
	}
	file.Settings = DefaultSettings()
	err = readJSON(path, &file, settings_json)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := file.Settings.Validate(); err != nil {
		return err
	}
	if file.SIWC != (SIWC{}) {
		if err := migrateSIWC(file.SIWC); err != nil {
			return err
		}
		// Remove credentials only after the separate file is safe.
		if err := writeJSON("settings.json", file.Settings, settings_json); err != nil {
			return err
		}
		siwc = file.SIWC
		is_siwc_loaded = true
	}
	settings = file.Settings
	is_settings_loaded = true
	return nil
}

func migrateSIWC(legacy SIWC) error {
	var saved SIWC
	err := readSIWC(&saved)
	if errors.Is(err, os.ErrNotExist) {
		return writeJSON("siwc.json", legacy)
	}
	if err != nil {
		return err
	}
	// A previous attempt may have saved siwc.json but failed to replace settings.json.
	if saved != legacy {
		return errors.New("settings.json and siwc.json contain different sign-in data; both files were kept")
	}
	return nil
}

func GetSettings() (Settings, error) {
	if !is_settings_loaded {
		if err := LoadSettings(); err != nil {
			return Settings{}, err
		}
	}
	return settings, nil
}

func SaveSettings(new_settings Settings) error {
	if err := new_settings.Validate(); err != nil {
		return err
	}
	// Migrate an old file even when the first operation is a save.
	if !is_settings_loaded {
		if err := LoadSettings(); err != nil {
			return err
		}
	}
	if err := writeJSON("settings.json", new_settings, settings_json); err != nil {
		return err
	}
	settings = new_settings
	is_settings_loaded = true
	return nil
}
