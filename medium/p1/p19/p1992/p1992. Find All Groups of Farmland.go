package p1992

func findFarmland(land [][]int) [][]int {
	m, n := len(land), len(land[0])
	res := [][]int{}
	group := 1
	var currGroup int
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if land[i][j] == 1 {
				if i > 0 && land[i-1][j] > 1 {
					currGroup = land[i-1][j] - 2
				} else if j > 0 && land[i][j-1] > 1 {
					currGroup = land[i][j-1] - 2
				} else {
					group++
					currGroup = group - 2
					res = append(res, []int{i, j, i, j})
				}
				land[i][j] = currGroup + 2
				res[currGroup][2] = i
				res[currGroup][3] = j
			}
		}
	}
	return res
}
