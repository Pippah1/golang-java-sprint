package sprint

import (
	"sort"
	"strings"
)

func AreAnagrams(str1, str2 string) bool {
	str1 = strings.ToLower(strings.ReplaceAll(str1, " ", ""))
	str2 = strings.ToLower(strings.ReplaceAll(str2, " ", ""))

	str1Slice := []rune(str1)
	str2Slice := []rune(str2)

	sort.Slice(str1Slice, func(i, j int) bool { return str1Slice[i] < str1Slice[j] })
	sort.Slice(str2Slice, func(i, j int) bool { return str2Slice[i] < str2Slice[j] })

	return string(str1Slice) == string(str2Slice)
}
