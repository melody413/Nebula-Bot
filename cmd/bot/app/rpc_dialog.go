package app

import (
	"fmt"
	"os"

	"github.com/ncruces/zenity"
)

func SelectFile(title string) (string, error) {
	path, err := zenity.SelectFile(zenity.Title(title))
	if err != nil {
		return "", err
	}

	if path != "" {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return "", fmt.Errorf("selected file does not exist: %s", path)
		}
	}

	return path, nil
}

func SelectFileFiltered(title string, filterDesc string, filterExt ...string) (string, error) {
	filter := zenity.FileFilter{Name: filterDesc, Patterns: filterExt}
	path, err := zenity.SelectFile(zenity.Title(title), filter)
	if err != nil {
		return "", err
	}

	if path != "" {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return "", fmt.Errorf("selected file does not exist: %s", path)
		}
	}

	return path, nil
}