package db

import (
	"os"
	"path/filepath"
)

func DBPath(appName string) (string, error) {

	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, appName, "app.db"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".local", "share", appName, "app.db"), nil
}
