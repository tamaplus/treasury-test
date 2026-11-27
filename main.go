package main

import (
	"log"
	"treasury/case4"
)

// case1
var arr = []int{-1, 1}

// case2
var (
	excludes = []int{0, 1, 0}
	nums     = []int{1259, 2601}
)

// case3
var (
	numsA = []int{1, 2, 2}
	numsB = []int{1, 2, 4}
)

// case4
var (
	num4 = 1223334
)

func main() {
	// log.Println("#### Case 1 ###")
	// case1.Case(arr)
	// log.Println("#### End of Case 1 ###")

	// log.Println("#### Case 2 ###")
	// res2, err2 := case2.Case(excludes, nums...)
	// log.Printf("%d, %v", res2, err2)
	// log.Println("#### End of Case 2 ###")

	// log.Println("#### Case 3 ###")
	// res3 := case3.Case(numsA, numsB)
	// log.Println(res3)
	// log.Println("#### End of Case 3 ###")

	log.Println("#### Case 4 ###")
	res4 := case4.Case(num4)
	log.Println(res4)
	log.Println("#### End of Case 4 ###")

	// log.Println("#### Case 5 ###")
	// case5.Case()
	// log.Println("#### End of Case 5 ###")
}
