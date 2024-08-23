package sprint

func Overlap(arr1, arr2 []int) []int {
	map1 := make(map[int]int)
	map2 := make(map[int]int)

	for _, num := range arr1 {
		map1[num]++
	}

	for _, num := range arr2 {
		map2[num]++
	}

	var result []int = []int{}

	for num, count1 := range map1 {
		if count2, found := map2[num]; found {
			for i := 0; i < min(count1, count2); i++ {
				result = append(result, num)
			}
		}
	}
	quickSort(result)

	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func quickSort(arr []int) {
	if len(arr) < 2 {
		return
	}

	left, right := 0, len(arr)-1
	pivot := len(arr) / 2

	arr[pivot], arr[right] = arr[right], arr[pivot]
	for i := range arr {
		if arr[i] < arr[right] {
			arr[i], arr[left] = arr[left], arr[i]
			left++
		}
	}

	arr[left], arr[right] = arr[right], arr[left]

	quickSort(arr[:left])
	quickSort(arr[left+1:])
}
