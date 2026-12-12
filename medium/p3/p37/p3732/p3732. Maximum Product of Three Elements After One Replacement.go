package p3732

const x = 100001
const y = 100000

func maxProduct(nums []int) int64 {
	mn0, mn1, mx0, mx1 := x, x, -x, -x
	for _, num := range nums {
		if num >= mx1 {
			mx0, mx1 = mx1, num
		} else if num > mx0 {
			mx0 = num
		}
		if num <= mn0 {
			mn0, mn1 = num, mn0
		} else if num < mn1 {
			mn1 = num
		}
	}
	return max(int64(mn0*mn1*y), int64(-y*mn0*mx1), int64(y*mx0*mx1))
}
