package main

func main() {
}

func isPalindromic(s string) bool {
	n := len(s)
	for i := 0; i < n/2; i++ {
		if !isPalindromicByte(s[i], s[n-1-i]) {
			return false
		}
	}
	if n%2 == 1 {
		if !isPalindromicByte(s[n/2], s[n/2]) {
			return false
		}
	}
	return true
}

func isPalindromicByte(a byte, b byte) bool {
	for i := 0; i < 8; i++ {
		if (a>>i)&1 != (b>>(7-i))&1 {
			return false
		}
	}
	return true
}
