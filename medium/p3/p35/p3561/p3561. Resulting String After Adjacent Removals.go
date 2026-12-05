package p3561

func resultingString(s string) string {
	stack := make([]byte, 0, len(s))
	stack = append(stack, s[0])
	for i := 1; i < len(s); i++ {
		if len(stack) > 0 && (stack[len(stack)-1]-'a' == (s[i]-'a'+25)%26 || stack[len(stack)-1]-'a' == (s[i]-'a'+27)%26) {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, s[i])
		}
	}
	return string(stack)
}

//abcdefghijklmnopqrstuvwxyz

func resultingString0(s string) string {
	queue := [26][]int{}
	for i := 0; i < 26; i++ {
		queue[i] = []int{}
	}
	mask := make([]bool, len(s))
	cnt := 0
	for i, ch := range s {
		c := ch - 'a'
		cPrev := (c + 25) % 26
		cNext := (c + 27) % 26
		if len(queue[cPrev]) > 0 {
			mask[i] = true
			mask[queue[cPrev][0]] = true
			queue[cPrev] = queue[cPrev][1:]
			cnt += 2
		} else if len(queue[cNext]) > 0 {
			mask[i] = true
			mask[queue[cNext][0]] = true
			queue[cNext] = queue[cNext][1:]
			cnt += 2
		} else {
			queue[c] = append(queue[c], i)
		}
	}

	res := make([]byte, 0, len(s)-cnt)
	for i, ch := range s {
		if !mask[i] {
			res = append(res, byte(ch))
		}
	}
	return string(res)
}
