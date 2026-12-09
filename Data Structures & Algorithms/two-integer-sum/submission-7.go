func twoSum(nums []int, target int) []int {
    
	seen := make(map[int]int)

	for i, val := range nums {
		numberWeNeed := target - val
		_, found := seen[numberWeNeed]
		if found {
			return []int{seen[numberWeNeed], i}
		}
		seen[val] = i
	}
	return nil
}
