package utils

import (
	"strconv"
	"strings"
)

func IntSliceToString(ids []int) string {
	strs := make([]string, len(ids))

	for i, id := range ids {
		strs[i] = strconv.Itoa(id)
	}

	return strings.Join(strs, ",")
}
func CategoryStringToSlice(category string) []int {
	var ids []int
	catIds := strings.SplitSeq(category, ",")
	for strCatId := range catIds {
		strCatId = strings.TrimSpace(strCatId)
		intCatId, err := strconv.Atoi(strCatId)
		if err == nil {
			ids = append(ids, intCatId)
		}
	}
	return ids
}
