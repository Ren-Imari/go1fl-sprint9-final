package main

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	sizes := []struct {
		size     int
		wantSize int
	}{
		{-1, 0},
		{0, 0},
		{5, 5},
		{100, 100},
	}

	for _, v := range sizes {
		data := generateRandomElements(v.size)

		require.NotNil(t, data)
		assert.Len(t, data, v.wantSize)

		for _, val := range data {
			require.Positive(t, val)
		}
	}
}

func TestMaximum(t *testing.T) {
	arrays := []struct {
		data    []int
		wantMax int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{1, 1, 1, 1}, 1},
		{[]int{1, 2, 3, 4, 5}, 5},
		{[]int{5, 4, 3, 2, 1}, 5},
	}
	for _, v := range arrays {
		assert.Equal(t, v.wantMax, maximum(v.data))
	}
}

func TestMaxChunks(t *testing.T) {
	arrays := []struct {
		data    []int
		wantMax int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{1, 1, 1, 1}, 1},
		{[]int{5, 4, 3, 2, 1}, 5},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{[]int{1, 2, 3, 1, 2, 3, 1, 2, 3, 10}, 10},
	}
	for _, v := range arrays {
		assert.Equal(t, v.wantMax, maxChunks(v.data))
	}
}
