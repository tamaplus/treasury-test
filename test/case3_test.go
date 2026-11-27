package test

import (
	"testing"
	"treasury/case3"

	"github.com/stretchr/testify/assert"
)

func TestCase3(t *testing.T) {
	type input struct {
		numsA []int
		numsB []int
	}
	type expected struct {
		res []int
	}
	type test struct {
		name     string
		input    input
		expected expected
	}

	testCases := []test{
		{name: "test-1", input: input{numsA: []int{1, 2}, numsB: []int{1, 3}}, expected: expected{res: []int{1}}},
		{name: "test-2", input: input{numsA: []int{1, 2, 2}, numsB: []int{1, 2, 4}}, expected: expected{res: []int{2, 1}}},
		{name: "test-3", input: input{numsA: []int{1, 2, 2}, numsB: []int{1, 2, 2, 4}}, expected: expected{res: []int{2, 1}}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := case3.Case(tc.input.numsA, tc.input.numsB)
			assert.Equal(t, tc.expected.res, res)
		})
	}
}
