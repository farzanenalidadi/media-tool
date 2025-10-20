package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var containsAnyTestCases = []struct {
	text           string
	args           []string
	expectedResult bool
}{
	{
		text:           "",
		args:           nil,
		expectedResult: false,
	},
	{
		text:           "Hello World",
		args:           []string{"This", "Hello"},
		expectedResult: true,
	},
	{
		text:           "Hello World",
		args:           []string{"This", "That"},
		expectedResult: false,
	},
}

var hasPrefixTestCases = []struct {
	text           string
	args           []string
	expectedResult bool
}{
	{
		text:           "",
		args:           nil,
		expectedResult: false,
	},
	{
		text:           "Hello World",
		args:           []string{"World", "Hell"},
		expectedResult: true,
	},
	{
		text:           "Hello World",
		args:           []string{"hello", "That"},
		expectedResult: false,
	},
}

func TestContainsAny_Success(t *testing.T) {

	for _, testCase := range containsAnyTestCases {
		contains := ContainsAny(testCase.text, testCase.args...)
		assert.Equal(t, testCase.expectedResult, contains)
	}
}

func TestHasAnyPrefix_Success(t *testing.T) {

	for _, testCase := range hasPrefixTestCases {
		contains := HasAnyPrefix(testCase.text, testCase.args...)
		assert.Equal(t, testCase.expectedResult, contains)
	}
}
