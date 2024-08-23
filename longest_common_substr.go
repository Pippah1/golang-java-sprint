package sprint

func LongestCommonSubstr(str1, str2 string) string {
	if len(str1) < 1 || len(str2) < 1 {
		return ""
	}

	if str1 == str2 {
		return str1
	}

	var longest string

	maxLen := len(str1)
	if len(str2) < maxLen {
		maxLen = len(str2)
	}

	for curLen := 1; curLen <= maxLen; curLen++ {
		for i := 0; i+curLen <= len(str1); i++ {
			for j := 0; j+curLen <= len(str2); j++ {
				if str1[i:i+curLen] == str2[j:j+curLen] {
					if curLen > len(longest) {
						longest = str1[i : i+curLen]
					}
				}
			}

		}
	}
	return longest
}
