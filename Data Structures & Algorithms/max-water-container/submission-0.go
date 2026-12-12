func maxArea(heights []int) int {
	left, right := 0, len(heights)-1
	best := 0

	for left < right {
		leftHeight, rightHeight := heights[left], heights[right]

		shorter := leftHeight
		if rightHeight < shorter {
			shorter = rightHeight
		}

		area := (right-left)*shorter
		if area > best {
			best = area
		}

		if leftHeight <= rightHeight {
			left++
		} else {
			right--
		}
	}
	return best
}
