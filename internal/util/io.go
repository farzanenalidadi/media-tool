package util

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	log "github.com/sirupsen/logrus"
)

func Close(c io.Closer) {
	if err := c.Close(); err != nil {
		log.Errorf("Failed to close %v: %v", c, err)
	}
}

func TempPathOf(path string) string {
	return filepath.Join(os.TempDir(), path)
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func MakeFileExecutable(filepath string) error {
	if runtime.GOOS != "windows" {
		if err := os.Chmod(filepath, 0755); err != nil {
			return fmt.Errorf("failed to chmod ffprobe: %w", err)
		}
	}
	return nil
}
