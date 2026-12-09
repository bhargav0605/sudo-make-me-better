// import "sort"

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
	fmt.Println(seen)

	numbers := make([]int, 0, len(seen))

	for number := range seen {
		numbers = append(numbers, number)
	}

	sort.Slice(numbers, func(i, j int) bool {
		return seen[numbers[i]] > seen[numbers[j]]
	})

	return numbers[:k]
}

