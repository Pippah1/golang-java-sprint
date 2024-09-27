package sprint

func LongestClimb(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	// Use the indexes of subarrays
	start, maxStart, maxEnd := 0, 0, 0

	// iterate through all elements of the array
	for i := 1; i < len(arr); i++ {
		if arr[i] > arr[i-1] {
			// is ascending
			continue
		} else {
			// Check if the current subarray is the longest found so far
			if i-start > maxEnd-maxStart {
				maxStart = start
				maxEnd = i
			}

			// Reset the start of the current subarray
			start = i
		}

	}

	// Final check after the loop ends
	if len(arr)-start > maxEnd-maxStart {
		maxStart = start
		maxEnd = len(arr)
	}

	return arr[maxStart:maxEnd]

}
