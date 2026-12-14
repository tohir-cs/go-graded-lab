//Tokhirbek Akramov 251ADB079
//Resources used: Tour of Go (https://go.dev/tour/), ChatGPT (https://chatgpt.com/share/6b1f93e5-4f04-83eb-bd1f-5d5e593d24a1)

package main

import (
	"math"
	"sync"
)

//fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123")
const (
	StudentName    = "Tokhirbek"
	StudentSurname = "Akramov"
	StudentID      = "251ADB079"
)

//Don't import "sort" or "slices" in this file. Sorting of chunks is done by
//SortChunk (in given.go); merging is your own code

//ChunkCount returns how many chunks n numbers are split into:
//ceil(sqrt(n)), but never fewer than 4
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

//SplitChunks splits nums into exactly k chunks, keeping the original order
//chunk sizes differ by at most 1, and the larger chunks come first
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k
	pos := 0
	for i := 0; i < k; i++ {
		sz := base
		if i < rem {
			sz++
		}
		//copy into new slice so original nums doesn't change
		c := make([]int, sz)
		copy(c, nums[pos:pos+sz])
		chunks[i] = c
		pos += sz
	}
	return chunks
}

//mergeTwo merges two sorted slices into one new sorted slice
func MergeTwo(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

//mergeAll merges any number of sorted chunks into one sorted slice
func MergeAll(chunks [][]int) []int {
	var res []int
	for _, ch := range chunks {
		res = MergeTwo(res, ch)
	}
	return res
}

//sortChunks calls sortFn on every chunk, each in its own goroutine,
//and returns only after all of them have finished
//AI (chatgpt): prompt "how to wait for goroutines in go" Link: https://chatgpt.com/share/6b1f93e5-4f04-83eb-bd1f-5d5e593d24a1
//Basically used WaitGroup idea from example, loop is my own
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, ch := range chunks {
		wg.Add(1)
		go func(s []int) {
			defer wg.Done()
			sortFn(s)
		}(ch)
	}
	wg.Wait()
}

//concurrentSort returns a new sorted slice with the numbers from nums
//using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll
//nums itself must not change
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	return nil, nil
}