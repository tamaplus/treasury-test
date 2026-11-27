package case3

import (
	"cmp"
	"slices"
)

func Case(numsA, numsB []int) (res []int) {
	mapA := map[int]bool{}
	for _, a := range numsA {
		mapA[a] = true
	}

	// numsB dibuat map untuk mencegah duplicate number
	// contoh case numsA = []int{1, 2} numsB = []int{1, 2, 2, 4}
	mapB := map[int]bool{}
	for _, a := range numsB {
		mapB[a] = true
	}

	for b := range mapB {
		if ok := mapA[b]; ok {
			res = append(res, b)
		}
	}

	slices.SortFunc(res, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	return
}
