// Daniels Dolgins 251RDC081
// Resources used: ChatGPT : https://chatgpt.com/share/6b1eab0e-7128-83ed-b6a3-75dcb6882929 Tour of Go https://go.dev/tour/moretypes/7, https://go.dev/tour/moretypes/14, https://go.dev/

package main

import "math"
import "sync"
import "strconv"
import "strings"
import "fmt"

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Daniels"
	StudentSurname = "Dolgins"
	StudentID      = "251RDC081"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (ChatGPT): prompt "what would be the best way to calculate the ceiling of square root of an int and get an int back?"
// Used math.Ceil(math.Sqrt(float64(n))), added the minimum 4 check myself.
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (ChatGPT): prompt "why does it skip when nums is 10 k is 4"
// Used (len(nums) % k) to give +1 size to first chunks.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	remainder := len(nums) % k

	start := 0
	for i := 0; i < k; i++ {
		chunkSize := size
		if i < remainder {
			chunkSize++
		}
		end := start + chunkSize
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	var result []int
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (ChatGPT): prompt "what is wrong? it keeps failing:(code)"
// Moved wg.Add(1) before starting goroutine
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}

	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (ChatGPT): prompt "how do i make each one into a int and get error if its not a number:(code). we need 1 number per line empty lines skipped, and the error has to say linex x, what do i change?"
// Used strconv.Atoi(f) in the loop and returned nil, err if conversion fails
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid number %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
