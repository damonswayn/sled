package io

import (
	"os"
	"path/filepath"
)

func DoesFileExist(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

func LoadFileContent(filePath string) ([]byte, error) {
	return os.ReadFile(filePath)
}

func SaveFileContent(filePath string, data []byte) error {
	return os.WriteFile(filePath, data, 0644)
}

func CanonicalisePath(filePath string) (string, error) {
	cleanPath := filepath.Clean(filePath)
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", err
	}

	canon, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			// If the path doesn't exist yet, fall back to the cleaned absolute path
			// so callers can still use it for file creation.
			return absPath, nil
		}
		return "", err
	}

	return canon, nil
}
