package main

import (
	"log"
	"treasury/case1"
	"treasury/case2"
	"treasury/case3"
	"treasury/case4"
	"treasury/case5"
)

var (
	// case1
	arr = []int{1, 2, 1, 6}

	// case2
	excludes = []int{0, 1, 0}
	nums     = []int{1259, 2601}

	// case3
	numsA = []int{1, 2, 2}
	numsB = []int{1, 2, 4}

	// case4
	num4 = 1223334

	// case5
	nums5 = []int{1, 2, 3, 4, 5}
)

func main() {
	log.Println("#### Case 1 ###")
	res1 := case1.Case(arr)
	log.Println(res1)
	log.Printf("#### End of Case 1 ###\n\n")

	log.Println("#### Case 2 ###")
	res2, err2 := case2.Case(excludes, nums...)
	log.Printf("%d, %v", res2, err2)
	log.Printf("#### End of Case 2 ###\n\n")

	log.Println("#### Case 3 ###")
	res3 := case3.Case(numsA, numsB)
	log.Println(res3)
	log.Printf("#### End of Case 3 ###\n\n")

	log.Println("#### Case 4 ###")
	res4 := case4.Case(num4)
	log.Println(res4)
	log.Printf("#### End of Case 4 ###\n\n")

	log.Println("#### Case 5 ###")
	res5 := case5.Case(nums5...)
	log.Println(res5)
	log.Printf("#### End of Case 5 ###\n\n")
}
