package main

import (
	"strconv"
	"strings"
)

func versionOlder(versionNew, versionOld string) bool {
	a := strings.Split(versionNew, ".")
	b := strings.Split(versionOld, ".")
	if len(a) != 3 || len(b) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		x, ex := strconv.Atoi(a[i])
		y, ey := strconv.Atoi(b[i])
		if ex != nil || ey != nil {
			return false
		}
		if x != y {
			return x < y
		}
	}
	return false
}
