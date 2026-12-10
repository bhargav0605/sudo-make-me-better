func productExceptSelf(nums []int) []int {
	ans := make([]int, len(nums))
	ans[0] = 1

	for i:=1;i<len(nums);i++ {
		ans[i] = ans[i-1] * nums[i-1]
	}

	suffix := 1
	for j:=len(nums)-2;j>=0;j-- {
		suffix *= nums[j+1]
		ans[j] *= suffix
	}
	return ans
}
