package handlers

import "strconv"

func parseInt32Param(value string, def int32) int32 {
	if value == "" {
		return def
	}
	parsed64, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed64 < 0 {
		return def
	}
	return int32(parsed64)
}
