package case5

import (
	"sync"
)

type xRes struct {
	val int
}

func Case(nums ...int) (res int) {
	xCh := make(chan xRes)
	var wg sync.WaitGroup

	l := len(nums)
	if l%2 != 0 {
		wg.Add(1)
		l -= 1
		go x(xCh, nums[l], nums[l], &wg)
	}

	for i := 0; i < l; i += 2 {
		wg.Add(1)
		go x(xCh, nums[i], nums[i+1], &wg)
	}

	go func() {
		wg.Wait()
		close(xCh)
	}()

	for x := range xCh {
		res += x.val
	}

	return
}

func x(xCh chan<- xRes, a, b int, wg *sync.WaitGroup) {
	defer wg.Done()
	xCh <- xRes{val: a * b}
}
