func topKFrequent(nums []int, k int) []int {

	seen := make(map[int]int)
	for _, value := range nums {
		_, found := seen[value]
		if !found {
			seen[value] = 1
			continue
		}
		seen[value]++
	}
	// fmt.Println(seen)
	// map -> sort
	// numbers := make([]int, 0, len(seen))

	// for number := range seen {
	// 	numbers = append(numbers, number)
	// }

	// sort.Slice(numbers, func(i, j int) bool {
	// 	return seen[numbers[i]] > seen[numbers[j]]
	// })

	// return numbers[:k]

	// map -> bucket
	buckets := make([][]int, len(nums)+1)
	for number, count := range seen {
		buckets[count] = append(buckets[count], number)
	}
	result := make([]int, 0, k)
	for count := len(nums); count > 0; count-- {
		for _, number := range buckets[count] {
			result = append(result, number)
			if len(result) == k {
				return result
			}
		}
	}
	return result
}

