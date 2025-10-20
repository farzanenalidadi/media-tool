package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var promptTestCases = []struct {
	prompt        string
	input         string
	defaultChoice bool
	expected      bool
}{
	{
		prompt:        "[1] Are you sure?",
		input:         "\n",
		defaultChoice: true,
		expected:      true,
	},

	{
		prompt:        "[2] Are you sure?",
		input:         "\n",
		defaultChoice: false,
		expected:      false,
	},

	{
		prompt:        "[3] Are you sure?",
		input:         "y",
		defaultChoice: false,
		expected:      true,
	},

	{
		prompt:        "[4] Are you sure?",
		input:         "n",
		defaultChoice: false,
		expected:      false,
	},

	{
		prompt:        "[5] Are you sure?",
		input:         "invalid\nn\n",
		defaultChoice: true,
		expected:      false,
	},
}

func TestAsk(t *testing.T) {
	for _, testCase := range promptTestCases {
		result := Ask(strings.NewReader(testCase.input), testCase.prompt, testCase.defaultChoice)
		assert.Equal(t, testCase.expected, result)
	}
}
