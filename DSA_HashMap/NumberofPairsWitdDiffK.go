package dsahashmap

func CountNumberOFPaisrsWithDiffK(nums []int, k int) int {
	count := 0
	m := make(map[int]int)
	for _, val := range nums {
		count += m[val-k] + m[val+k]
		m[val]++
	}
	return count
}
