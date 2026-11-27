package test

import (
	"errors"
	"testing"
	"treasury/case2"

	"github.com/stretchr/testify/assert"
)

func TestCase2(t *testing.T) {
	type input struct {
		exclude []int
		nums    []int
	}
	type expected struct {
		res int
		err error
	}
	type test struct {
		name     string
		input    input
		expected expected
	}

	testCases := []test{
		{name: "test-1", input: input{exclude: []int{0, 1, 0}, nums: []int{1000, 1010}}, expected: expected{res: 0, err: errors.New("not found")}},
		{name: "test-2", input: input{exclude: []int{0, 1, 0}, nums: []int{1259, 2601}}, expected: expected{res: 62952, err: nil}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := case2.Case(tc.input.exclude, tc.input.nums...)
			assert.Equal(t, tc.expected.res, res)
			assert.Equal(t, tc.expected.err, err)
		})
	}
}
