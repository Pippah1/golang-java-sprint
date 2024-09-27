package sprint

func IsSorted(f func(a, b string) int, arr []string) bool {
	if len(arr) <= 1 {
		return true // A single element or empty array is always sorted
	}

	var ascending bool = true
	var descending bool = true

	for i := 0; i < len(arr)-1; i++ {
		comparison := f(arr[i], arr[i+1])

		if comparison > 0 {
			ascending = false
		}
		if comparison < 0 {
			descending = false
		}

		// Early exit: if both ascending and descending are false
		if !ascending && !descending {
			return false
		}
	}

	return ascending || descending

}

func StrCompare(a, b string) int {
	if a == b {
		return 0
	}

	if a < b {
		return -1
	}

	return 1
}
