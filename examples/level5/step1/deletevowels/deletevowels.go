package deletevowels

import "strings"

func DeleteVowels(s string) string {
	vowels := "aeiouAEIOU"
	var result strings.Builder

	for _, char := range s {
		if !strings.ContainsRune(vowels, char) {
			result.WriteRune(char)
		}
	}

	return result.String()
}
