package case1

import "slices"

// func GO(arr []int) int
// if arr contains negative and positive number, should return 0
// if arr only have positive number, return the smallest number (except 0)
// if arr only have negative number, return the biggest number (except 0)
// e.g:
// arr = [-1,1], the function should return 0
// arr = a, then function should return -2
// arr = [1,2,1,6], the function should return 3

// untuk case1 dikerjakan berdasarkan pseudocode yg tertulis
// example di case1 yg diberikan tidak sesuai dg pseudocode
func Case(nums []int) int {
	minNum := slices.Min(nums)
	maxNum := slices.Max(nums)

	if minNum < 0 && maxNum > 0 {
		return 0
	} else if minNum > 0 {
		return minNum
	} else if maxNum < 0 {
		return maxNum
	}
	return 0
}
