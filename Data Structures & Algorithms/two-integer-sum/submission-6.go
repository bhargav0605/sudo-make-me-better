func twoSum(nums []int, target int) []int {
    
	for i:=0;i<len(nums);i++{
		for j:=i+1;j<len(nums);j++{
			answer := nums[i] + nums[j]
			if answer == target {
				return []int{i, j}
			}
		}
	}
	return []int{}
}
