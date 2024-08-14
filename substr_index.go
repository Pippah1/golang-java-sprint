package sprint

func SubstrIndex(s string, toFind string) int {
	var toFindLen int = len(toFind)

	if s == toFind {
		return 0
	}

	for i := 0; i < len(s); i++ {
		if i+toFindLen <= len(s) && s[i:i+toFindLen] == toFind {
			return i
		}
	}
	return -1
}
