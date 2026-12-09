func twoSum(nums []int, target int) []int {
    
	seen := make(map[int]int)

	for i, val := range nums {
		numberWeNeed := target - val
		if previous, found := seen[numberWeNeed]; found {
			return []int{previous, i}
		}
		seen[val] = i
	}
	return nil
}
