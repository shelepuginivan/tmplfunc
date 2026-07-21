package tmplfunc

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func replace(args ...string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("missing input")
	}

	oldnew := args[:len(args)-1]
	input := args[len(args)-1]

	if len(oldnew)%2 != 0 {
		return "", fmt.Errorf("expected even number of arguments")
	}

	return strings.NewReplacer(oldnew...).Replace(input), nil
}

func ljust(n int, input string) string {
	remaining := n - utf8.RuneCountInString(input)
	if remaining <= 0 {
		return input
	}

	return input + strings.Repeat(" ", remaining)
}

func rjust(n int, input string) string {
	remaining := n - utf8.RuneCountInString(input)
	if remaining <= 0 {
		return input
	}

	return strings.Repeat(" ", remaining) + input
}

func center(n int, input string) string {
	remaining := n - utf8.RuneCountInString(input)
	if remaining <= 0 {
		return input
	}

	left := remaining / 2
	right := remaining - left

	return strings.Repeat(" ", left) + input + strings.Repeat(" ", right)
}
