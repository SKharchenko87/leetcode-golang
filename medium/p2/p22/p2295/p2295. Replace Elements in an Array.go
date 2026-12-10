package p2295

func arrayChange(nums []int, operations [][]int) []int {
	mapping := make(map[int]int, len(nums))
	for i, num := range nums {
		mapping[num] = i + 1
	}
	for _, operation := range operations {
		old := operation[0]
		new := operation[1]
		i := mapping[old] - 1
		delete(mapping, old)
		mapping[new] = i + 1
		nums[i] = new
	}
	return nums
}

var mapping = [1000001]int{}

func arrayChange0(nums []int, operations [][]int) []int {
	for i, num := range nums {
		mapping[num] = i + 1
	}
	for _, operation := range operations {
		old := operation[0]
		new := operation[1]
		i := mapping[old] - 1
		mapping[old] = 0
		mapping[new] = i + 1
		nums[i] = new
	}
	return nums
}
