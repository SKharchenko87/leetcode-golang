package p2301

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	// m := make(map[[2]byte]bool, len(mappings))
	m := [256][256]bool{}
	// m := [128][128]bool{}
	for i := 0; i < len(mappings); i++ {
		m[mappings[i][0]][mappings[i][1]] = true
	}
LOOP:
	for i := 0; i < len(s)-len(sub)+1; i++ {
		for j := 0; j < len(sub); j++ {
			if !(s[i+j] == sub[j] || m[sub[j]][s[i+j]]) {
				continue LOOP
			}
		}
		return true
	}
	return false
}

func matchReplacement0(s string, sub string, mappings [][]byte) bool {
	m := make(map[[2]byte]bool, len(mappings))
	for i := 0; i < len(mappings); i++ {
		k := [2]byte{mappings[i][0], mappings[i][1]}
		m[k] = true
	}
LOOP:
	for i := 0; i < len(s)-len(sub)+1; i++ {
		for j := 0; j < len(sub); j++ {
			if !(s[i+j] == sub[j] || m[[2]byte{sub[j], s[i+j]}]) {
				continue LOOP
			}
		}
		return true
	}
	return false
}
