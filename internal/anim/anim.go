// Package anim provides webp animation frame math: delay/timestamp
// merging and frame iteration helpers.
package anim

import (
	"image"
	"iter"
)

type mergedFrame struct {
	// Delay of the merged frame, in milliseconds.
	Delay int
	// Indexes of the source frames shown during the merged frame.
	Frames []int
}

// mergeTimeSeries merges two per-frame delay series, looping the second one
// until the first one ends. The merge itself works on cumulative timestamps;
// inputs and output stay per-frame delays.
func mergeTimeSeries(first, second []int) []mergedFrame {
	// if second is static
	if len(second) == 1 && second[0] == 0 {
		res := make([]mergedFrame, 0, len(first))
		for i, d := range first {
			res = append(res, mergedFrame{
				Delay:  d,
				Frames: []int{i, 0},
			})
		}
		return res
	}

	firstTimestamps := DelaysToTimestamps(first)
	secondTimestamps := DelaysToTimestamps(second)

	type mergedTimestamp struct {
		Timestamp int
		Frames    []int
	}

	res := make([]mergedTimestamp, 0, len(first)+len(second))
	i, j := 0, 0
	secondOffset := 0
	for i < len(first) {
		var m mergedTimestamp
		switch {
		case firstTimestamps[i] < secondTimestamps[j]+secondOffset:
			m = mergedTimestamp{
				Timestamp: firstTimestamps[i],
				Frames:    []int{i, j},
			}
			i++
		case firstTimestamps[i] > secondTimestamps[j]+secondOffset:
			m = mergedTimestamp{
				Timestamp: secondTimestamps[j] + secondOffset,
				Frames:    []int{i, j},
			}
			j++
			if j == len(second) {
				j = 0
				secondOffset += secondTimestamps[len(second)-1]
			}
		case firstTimestamps[i] == secondTimestamps[j]+secondOffset:
			m = mergedTimestamp{
				Timestamp: firstTimestamps[i],
				Frames:    []int{i, j},
			}
			i++
			j++
			if j == len(second) {
				j = 0
				secondOffset += secondTimestamps[len(second)-1]
			}
		}
		res = append(res, m)
	}

	// cumulative timestamps back to per-frame delays
	merged := make([]mergedFrame, len(res))
	prev := 0
	for k, m := range res {
		merged[k] = mergedFrame{
			Delay:  m.Timestamp - prev,
			Frames: m.Frames,
		}
		prev = m.Timestamp
	}
	return merged
}

func MergeTimeSeries(first, second []int) []mergedFrame {
	if len(first) == 0 || len(second) == 0 {
		panic("time series must not be empty")
	}

	firstTotal := first[len(first)-1]
	for _, d := range first[:len(first)-1] {
		firstTotal += d
	}
	secondTotal := second[len(second)-1]
	for _, d := range second[:len(second)-1] {
		secondTotal += d
	}

	if firstTotal < secondTotal {
		res := mergeTimeSeries(second, first)
		for i := range res {
			res[i].Frames = []int{
				res[i].Frames[1],
				res[i].Frames[0],
			}
		}
		return res
	}

	return mergeTimeSeries(first, second)
}

func DelaysToTimestamps(delays []int) []int {
	timestamps := make([]int, len(delays))
	sum := 0
	for i, d := range delays {
		sum += d
		timestamps[i] = sum
	}
	return timestamps
}

// RGBA returns the frame as an RGBA image.
// webp.DecodeAll decodes every frame as *image.RGBA,
// so this assertion always holds for emotes loaded via the repository.
func RGBA(img image.Image) *image.RGBA {
	return img.(*image.RGBA)
}

func ToRGBAs(frames []image.Image) iter.Seq2[int, *image.RGBA] {
	return func(yield func(int, *image.RGBA) bool) {
		for i, frame := range frames {
			if !yield(i, RGBA(frame)) {
				return
			}
		}
	}
}
