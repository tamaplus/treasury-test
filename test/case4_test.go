package test

import (
	"testing"
	"treasury/case4"

	"github.com/stretchr/testify/assert"
)

func TestCase4(t *testing.T) {
	type input struct {
		num int
	}
	type expected struct {
		res map[int]int
	}
	type test struct {
		name     string
		input    input
		expected expected
	}

	testCases := []test{
		{name: "test-1", input: input{num: 1223334}, expected: expected{res: map[int]int{1: 1, 2: 2, 3: 3, 4: 1}}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := case4.Case(tc.input.num)
			assert.Equal(t, tc.expected.res, res)
		})
	}
}
