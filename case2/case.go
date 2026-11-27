package case2

import (
	"errors"
	"strconv"
)

func Case(exclude []int, nums ...int) (res int, err error) {
	var strNums, newStrNums string
	mapExclude := map[string]bool{}

	for _, e := range exclude {
		strE := strconv.Itoa(e)
		mapExclude[strE] = true
	}

	for _, num := range nums {
		strNums += strconv.Itoa(num)

	}

	for i := len(strNums) - 1; i >= 0; i-- {
		if !mapExclude[string(strNums[i])] {
			newStrNums += string(strNums[i])
		}
	}

	res, _ = strconv.Atoi(newStrNums)
	if res == 0 {
		err = errors.New("not found")
	}
	return
}
