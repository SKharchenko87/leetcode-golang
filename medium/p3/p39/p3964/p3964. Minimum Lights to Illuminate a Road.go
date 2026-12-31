package p3964

func minLights(lights []int) int {
	n := len(lights)
	illuminate := make([]bool, n)
	mx := -1
	for i := 0; i < n; i++ {
		if lights[i] > 0 {
			mx = max(mx, min(n-1, i+lights[i]))
		}
		if mx >= i {
			illuminate[i] = true
		}
	}
	mx = n
	for i := n - 1; i >= 0; i-- {
		if lights[i] > 0 {
			mx = min(mx, max(0, i-lights[i]))
		}
		if mx <= i {
			illuminate[i] = true
		}
	}
	res := 0
	for i := 0; i < n; i++ {
		if !illuminate[i] {
			res++
			j := i
			for ; j < min(n, i+3); j++ {
				illuminate[j] = true
			}
			i = j - 1
		}
	}
	return res
}
