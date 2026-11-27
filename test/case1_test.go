package test

import (
	"testing"
	"treasury/case1"

	"github.com/stretchr/testify/assert"
)

func TestCase1(t *testing.T) {
	type test struct {
		name     string
		input    []int
		expected int
	}

	testCases := []test{
		{name: "test-1", input: []int{-1, 1}, expected: 0},
		{name: "test-2", input: []int{-1, -7, -5}, expected: -1},
		{name: "test-3", input: []int{1, 2, 1, 6}, expected: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := case1.Case(tc.input)
			assert.Equal(t, tc.expected, res)
		})
	}
}
