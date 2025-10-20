package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFileExists_Success(t *testing.T) {

	exists := FileExists(".")

	assert.True(t, exists)
}

func TestFileExists_Fail(t *testing.T) {

	exists := FileExists("./nowhere")

	assert.False(t, exists)
}

func TestTempPathOf(t *testing.T) {
	assert.Equal(t, filepath.Join(os.TempDir(), "a"), TempPathOf("a"))
}
