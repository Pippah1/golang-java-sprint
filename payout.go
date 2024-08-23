package sprint

func Payout(amount int, denominations []int) (payout []int) {

	sortDescending(denominations)

	var result []int

	for _, denom := range denominations {
		for amount >= denom {
			amount -= denom
			result = append(result, denom)
		}
	}

	if amount == 0 {
		return result
	}

	return []int{}

}

func sortDescending(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			if arr[i] < arr[j] {
				arr[i], arr[j] = arr[j], arr[i]
			}
		}
	}
}
