package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFFProbeDownloadInfo(t *testing.T) {
	_, filename := FFProbeDownloadInfo()

	assert.True(t, strings.HasPrefix(filename, TempPathOf("ffprobe")))
}
