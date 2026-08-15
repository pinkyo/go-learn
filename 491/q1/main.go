package main

func main() {
}

func trimTrailingVowels(s string) string {
	lastVowelIndex := len(s) - 1
	for lastVowelIndex >= 0 && isVowel(s[lastVowelIndex]) {
		lastVowelIndex--
	}
	return s[:lastVowelIndex+1]
}

func isVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'
}
