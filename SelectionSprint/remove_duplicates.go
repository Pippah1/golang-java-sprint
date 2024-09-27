package sprint

func RemoveDuplicates(arr []int) []int {
	// map uniques
	// add uniques to result
	var uniqueMap map[int]int = make(map[int]int)
	var result []int
	for _, number := range arr {
		if uniqueMap[number] == 0 {
			uniqueMap[number]++
			result = append(result, number)
		}
	}
	return result
}
