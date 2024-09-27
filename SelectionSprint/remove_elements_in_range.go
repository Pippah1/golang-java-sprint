package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	length := len(arr)

	// Adjust negative indices
	if from < 0 {
		from = 0
	}
	if to < 0 {
		to = 0
	}

	// Adjust indices that are out of bounds
	if from > length {
		from = length
	}
	if to > length {
		to = length
	}

	// Swap if from is greater than to
	if from > to {
		from, to = to, from
	}

	// Return the array with elements removed between from and to
	return append(arr[:from], arr[to:]...)
}
