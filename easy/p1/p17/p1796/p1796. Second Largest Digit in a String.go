package p1796

func secondHighest(s string) int {
	digits := [10]bool{}
	for _, ch := range s {
		if '0' <= ch && ch <= '9' {
			digits[ch-'0'] = true
		}
	}
	second := false
	for i := 9; i >= 0; i-- {
		if digits[i] {
			if second {
				return i
			}
			second = true
		}
	}
	return -1
}
