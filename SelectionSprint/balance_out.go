package sprint

func BalanceOut(arr []bool) []bool {
	IsTrue := 0
	IsFalse := 0

	for _, value := range arr {
		if value {
			IsTrue++
		} else {
			IsFalse++
		}
	}

	difference := IsTrue - IsFalse
	additionalValues := []bool{}

	if difference > 0 {
		additionalValues = make([]bool, difference)
	} else if difference < 0 {
		additionalValues = make([]bool, -difference)
		for i := range additionalValues {
			additionalValues[i] = true
		}
	}
	result := append(arr, additionalValues...)

	return result
}
