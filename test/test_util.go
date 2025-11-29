package test

import (
	"path/filepath"
	"runtime"
	"testing"
)

func GetCurrentTestPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not get caller information")
	}

	return filepath.Dir(file)
}
