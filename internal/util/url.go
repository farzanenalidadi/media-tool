package util

import (
	"net/url"

	log "github.com/sirupsen/logrus"
)

// ValidHttpUrl checks if the given uri string is a valid HTTP or HTTPS URL.
// returns true if the URL is well-formed, has a scheme of http or https, and a non-empty host.
func ValidHttpUrl(uri string) bool {
	requestURI, err := url.ParseRequestURI(uri)

	if err != nil {
		return false
	}

	if requestURI.Scheme != "http" && requestURI.Scheme != "https" {
		return false
	}

	if requestURI.Host == "" {
		return false
	}

	return true
}

func ResolveHttpUrl(base string, uri string) string {

	baseUrl, err := url.Parse(base)
	if err != nil {
		log.Error("Failed to parse the base url", base)
		return ""
	}
	rel, err := url.Parse(uri)
	if err != nil {
		log.Error("Failed to parse the URI: ", uri)
		return ""
	}
	var dest = ""
	if rel.Scheme == "http" || rel.Scheme == "https" {
		dest = uri
	} else {
		dest = baseUrl.ResolveReference(rel).String()
	}

	if !ValidHttpUrl(dest) {
		return ""
	}
	return dest
}
