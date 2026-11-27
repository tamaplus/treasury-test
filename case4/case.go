package case4

import "strconv"

func Case(num int) map[int]int {
	strNum := strconv.Itoa(num)
	filteredNum := map[int]int{}

	for _, s := range strNum {
		digit, _ := strconv.Atoi(string(s))
		if t, ok := filteredNum[digit]; ok {
			filteredNum[digit] = t + 1
		} else {
			filteredNum[digit] = 1
		}
	}

	return filteredNum
}
