package util

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidHttpUrl_Success(t *testing.T) {

	valid := ValidHttpUrl("http://google.com")

	assert.True(t, valid)

	valid = ValidHttpUrl("https://google.com")

	assert.True(t, valid)
}

func TestIsValidHttpUrl_InvalidProtocol(t *testing.T) {

	valid := ValidHttpUrl("ftp://google.com")

	assert.False(t, valid)
}

func TestIsValidHttpUrl_NoProtocol(t *testing.T) {

	valid := ValidHttpUrl("google.com")

	assert.False(t, valid)
}

func TestIsValidHttpUrl_NoHost(t *testing.T) {

	valid := ValidHttpUrl("http://")

	assert.False(t, valid)

	valid = ValidHttpUrl("https://")

	assert.False(t, valid)
}

func TestResolveHttpUrl_Success(t *testing.T) {

	url := ResolveHttpUrl("http://example.com", "relativeUrl")

	assert.Equal(t, "http://example.com/relativeUrl", url)
}

func TestResolveHttpUrl_InvalidBase(t *testing.T) {

	url := ResolveHttpUrl("http://example.com/%ZZ", "relativeUrl")

	assert.Equal(t, "", url)
}

func TestResolveHttpUrl_InvalidRelativePath(t *testing.T) {

	url := ResolveHttpUrl("http://example.com/", "%ZZ")

	assert.Equal(t, "", url)
}

func TestResolveHttpUrl_UriIsAbsolute(t *testing.T) {

	url := ResolveHttpUrl("http://example.com", "https://otherexample.com/")

	assert.Equal(t, "https://otherexample.com/", url)
}

func TestResolveHttpUrl_ResultIsInvalidHTTPUrl(t *testing.T) {

	url := ResolveHttpUrl("example", "00")

	assert.Equal(t, "", url)

	url = ResolveHttpUrl("example", "https://otherexample.com/")

	assert.Equal(t, "https://otherexample.com/", url)

	url = ResolveHttpUrl("ftp://example.com", "https://otherexample.com/")

	assert.Equal(t, "https://otherexample.com/", url)

	url = ResolveHttpUrl("ftp://example.com", "relPath")

	assert.Equal(t, "", url)
}

func ExampleValidHttpUrl() {
	ok := ValidHttpUrl("https://go.dev")
	fmt.Println(ok) // Should print true
}
