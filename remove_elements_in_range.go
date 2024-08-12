package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {

	n := len(arr)

	if from < 0 {
		from = n + from
	}

	if to < 0 {
		to = n + to
	}

	if from < 0 {
		from = 0
	}

	if to > n {
		to = n
	}

	if from > to {
		from, to = to, from
	}

	var a []float64

	for i := 0; i < n; i++ {
		for i < from || i > to {
			a = append(a, arr[i])
		}
	}

	return a //pls
}
