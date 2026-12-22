package app

import (
	"errors"
	"os"
)

// readKeybindingsText returns the raw file text, or "" when the file is absent.
func readKeybindingsText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}
