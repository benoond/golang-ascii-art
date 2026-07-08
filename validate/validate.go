package validate

import "strings"


func ValidateInput(input string) []string {
	
	cleanInput:=strings.ReplaceAll(input, "\\n", "\n")

	inputSlice:=strings.Split(cleanInput, "\n")

	return inputSlice
}