package util

import "strings"

func ContainsAny(text string, args ...string) bool {
	for _, item := range args {
		if strings.Contains(text, item) {
			return true
		}
	}
	return false
}

func HasAnyPrefix(text string, args ...string) bool {
	for _, item := range args {
		if strings.HasPrefix(text, item) {
			return true
		}
	}
	return false
}
