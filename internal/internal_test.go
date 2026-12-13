package internal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMergeTimeSeries(t *testing.T) {
	for _, test := range []struct {
		name          string
		first, second []int
		want          []mergedFrame
	}{
		{
			name:   "static second",
			first:  []int{100, 30, 40},
			second: []int{0},
			want: []mergedFrame{
				{Delay: 100, Frames: []int{0, 0}},
				{Delay: 30, Frames: []int{1, 0}},
				{Delay: 40, Frames: []int{2, 0}},
			},
		},
		{
			name:   "interleaved",
			first:  []int{30, 30, 30},
			second: []int{40, 40},
			want: []mergedFrame{
				{Delay: 30, Frames: []int{0, 0}},
				{Delay: 10, Frames: []int{1, 0}},
				{Delay: 20, Frames: []int{1, 1}},
				{Delay: 20, Frames: []int{2, 1}},
				{Delay: 10, Frames: []int{2, 0}},
			},
		},
		{
			name:   "second loops",
			first:  []int{50, 50},
			second: []int{30, 30, 40},
			want: []mergedFrame{
				{Delay: 30, Frames: []int{0, 0}},
				{Delay: 20, Frames: []int{0, 1}},
				{Delay: 10, Frames: []int{1, 1}},
				{Delay: 40, Frames: []int{1, 2}},
			},
		},
		{
			name:   "first is shorter and loops",
			first:  []int{10, 10},
			second: []int{30},
			want: []mergedFrame{
				{Delay: 10, Frames: []int{0, 0}},
				{Delay: 10, Frames: []int{1, 0}},
				{Delay: 10, Frames: []int{0, 0}},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := MergeTimeSeries(test.first, test.second)
			require.Equal(t, test.want, got)
		})
	}
}

func TestDelaysToTimestamps(t *testing.T) {
	require.Equal(t, []int{30, 60, 90}, DelaysToTimestamps([]int{30, 30, 30}))
}
