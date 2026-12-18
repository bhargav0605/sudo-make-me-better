func minEatingSpeed(piles []int, h int) int {
	high := slices.Max(piles[:])
	low := 1
	for low <= high {
		mid := low + (high - low) / 2
		totalHour := helper(mid, piles)
		if totalHour <= h {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return low
}

func helper(mid int, piles []int) int{
	totalHour := 0
	for i:=0;i<len(piles);i++ {
		totalHour = totalHour + int(math.Ceil(float64(piles[i]) / float64(mid)))
	}
	return totalHour
}
