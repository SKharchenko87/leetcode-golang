package p1961

func isPrefixString(s string, words []string) bool {
	is := 0
	for iw := 0; iw < len(words); iw++ {
		for i := 0; i < len(words[iw]); i++ {
			if is == len(s) || s[is] != words[iw][i] {
				return false
			}
			is++
		}
		if is == len(s) {
			return true
		}
	}
	return false
}
