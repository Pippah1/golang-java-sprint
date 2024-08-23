package sprint

func BubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

func Overlap(arr1, arr2 []int) []int {
	BubbleSort(arr1)
	BubbleSort(arr2)

	var result []int
	i, j := 0, 0

	for i < len(arr1) && j < len(arr2) {
		if arr1[i] == arr2[j] {
			count1, count2 := 0, 0
			for k := i; k < len(arr1) && arr1[k] == arr1[i]; k++ {
				count1++
			}
			for k := j; k < len(arr2) && arr2[k] == arr2[j]; k++ {
				count2++
			}
			for count1 > 0 && count2 > 0 {
				result = append(result, arr1[i])
				count1--
				count2--
			}
			i++
			j++
		} else if arr1[i] < arr2[j] {
			i++
		} else {
			j++
		}
	}
	return result
}
