package arrays

import "slices"

func isValid(s string) bool {

	brackets := make(map[string]string, 3)
	brackets[")"] = "("
	brackets["}"] = "{"
	brackets["]"] = "["

	openBracketsList := []string{"(", "{", "["}

	stack := []string{}

	for i := range len(s) {

		if slices.Contains(openBracketsList, string(s[i])) {
			stack = append(stack, string(s[i]))
		} else {
			// now current bracket is a closing one
			if len(stack) == 0 || stack[len(stack)-1] != brackets[string(s[i])] {
				return false
			}

			stack = stack[:len(stack)-1]

		}
	}

	if len(stack) > 0 {
		return false
	}

	return true

}
