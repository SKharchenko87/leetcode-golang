package p3884

func firstMatchingIndex(s string) int {
	for i := 0; i < (len(s)+1)/2; i++ {
		if s[i] == s[len(s)-i-1] {
			return i
		}
	}
	return -1
}
