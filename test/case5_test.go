package test

import (
	"testing"
	"treasury/case5"

	"github.com/stretchr/testify/assert"
)

func TestCase5(t *testing.T) {
	type input struct {
		num []int
	}
	type expected struct {
		res int
	}
	type test struct {
		name     string
		input    input
		expected expected
	}

	testCases := []test{
		{name: "test-1", input: input{num: []int{1, 2, 3, 4}}, expected: expected{res: 14}},
		{name: "test-2", input: input{num: []int{1, 2, 3, 4, 5}}, expected: expected{res: 39}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := case5.Case(tc.input.num...)
			assert.Equal(t, tc.expected.res, res)
		})
	}
}
