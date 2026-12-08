package p2256

import "math"

func minimumAverageDifference(nums []int) int {
	l := len(nums)
	if l == 1 {
		return 0
	}
	sum := 0
	for _, n := range nums {
		sum += n
	}

	prevSum := 0
	res := -1
	diffRes := math.MaxInt

	for i := 0; i < l-1; i++ {
		prevSum = prevSum + nums[i]
		diff := abs(prevSum/(i+1) - (sum-prevSum)/(l-i-1))
		if diffRes > diff {
			diffRes = diff
			res = i
		}
	}

	if diffRes > sum/l {
		diffRes = sum / l
		res = l - 1
	}

	return res
}

func minimumAverageDifference0(nums []int) int {
	l := len(nums)
	if l == 1 {
		return 0
	}
	prefSum := make([]int, l)
	sum := 0
	for i, n := range nums {
		sum += n
		prefSum[i] = sum
	}
	res := 0
	diffRes := abs(nums[0] - (sum-nums[0])/(l-1))

	for i := 1; i < l-1; i++ {
		left := prefSum[i]
		right := sum - prefSum[i]
		diff := abs(left/(i+1) - right/(l-i-1))
		if diffRes > diff {
			diffRes = diff
			res = i
		}
	}

	if diffRes > sum/l {
		diffRes = sum / l
		res = l - 1
	}

	return res
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
