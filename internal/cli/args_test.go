package cli

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse_Success(t *testing.T) {
	parser := NewParser(io.Discard)

	parameters, err := parser.Parse([]string{"-p", "http://helloworld.com"})

	assert.NoError(t, err)
	assert.NotNil(t, parameters)
	assert.Equal(t, "http://helloworld.com", parameters.URL)
}

func TestParse_MissingParameter(t *testing.T) {
	parser := NewParser(io.Discard)

	parameters, err := parser.Parse([]string{"http://helloworld.com"})

	assert.Error(t, err)
	assert.Nil(t, parameters)
}

func TestParse_InvalidParameter(t *testing.T) {
	parser := NewParser(io.Discard)

	parameters, err := parser.Parse([]string{"--invalid", "http://helloworld.com"})

	assert.Error(t, err)
	assert.Nil(t, parameters)
}

func TestParse_InvalidParameterValue(t *testing.T) {
	parser := NewParser(io.Discard)

	parameters, err := parser.Parse([]string{"-p", "helloworld.com"})

	assert.Error(t, err)
	assert.Nil(t, parameters)
}

func TestParse_UsageOutput(t *testing.T) {
	var out bytes.Buffer
	parser := NewParser(&out)

	parameters, err := parser.Parse([]string{"--invalid", "http://helloworld.com"})

	assert.Error(t, err)
	assert.Nil(t, parameters)

	output := out.String()

	assert.Contains(t, output, "Usage:")
	assert.Contains(t, output, "app -p <url>")
	assert.Contains(t, output, "-p string")
	assert.Contains(t, output, "https://sample.com/file.hls")

}
