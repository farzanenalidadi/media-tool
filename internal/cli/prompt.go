package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func Ask(reader io.Reader, prompt string, defaultChoice bool) bool {

	r := bufio.NewReader(reader)
	var hint = "reject"
	if defaultChoice {
		hint = "accept"
	}
	for {
		fmt.Printf("%s [%s] (press enter to %s): ", prompt, "y/n", hint)
		input, _ := r.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		case "":
			return defaultChoice
		default:
			fmt.Println("Please answer with yes or no (y/n).")
		}
	}
}
