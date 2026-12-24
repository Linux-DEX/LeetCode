/*
Suppose an array of length n sorted in ascending order is rotated between 1 and n times. For example, the array nums = [0,1,2,4,5,6,7] might become:

[4,5,6,7,0,1,2] if it was rotated 4 times.
[0,1,2,4,5,6,7] if it was rotated 7 times.
Notice that rotating an array [a[0], a[1], a[2], ..., a[n-1]] 1 time results in the array [a[n-1], a[0], a[1], a[2], ..., a[n-2]].

Given the sorted rotated array nums of unique elements, return the minimum element of this array.

You must write an algorithm that runs in O(log n) time.

Example 1:
Input: nums = [3,4,5,1,2]
Output: 1
Explanation: The original array was [1,2,3,4,5] rotated 3 times.

Example 2:
Input: nums = [4,5,6,7,0,1,2]
Output: 0
Explanation: The original array was [0,1,2,4,5,6,7] and it was rotated 4 times.

Example 3:
Input: nums = [11,13,15,17]
Output: 11
Explanation: The original array was [11,13,15,17] and it was rotated 4 times.
*/

package main

import "fmt"

type Solution struct{}

// Time Complexity : O(n) , Space Complexity : O(1)
func (s Solution) brute(nums []int) int {
	minVal := nums[0]
	for _, val := range nums[1:] {
		if val < minVal {
			minVal = val
		}
	}

	return minVal
}

// Time Complexity : O(n) , Space Complexity : O(1)
func (s Solution) best(nums []int) int {
	for i := 1; i < len(nums); i++ {
		if nums[i] < nums[i-1] {
			return nums[i]
		}
	}
	return nums[0]
}

// Time Complexity : O(log n) , Space Complexity : O(1)
func (s Solution) optimal(nums []int) int {
	left, right := 0, len(nums)-1

	for left < right {
		mid := (left + right) / 2
		if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			right = mid
		}
	}

	return nums[left]
}

// Helper: Print result
func printResult(label string, got, want int) {
	if got == want {
		fmt.Printf("%s : %d (Ok)\n", label, got)
	} else {
		fmt.Printf("%s : Mismatch, got %d, want %d\n", label, got, want)
	}
}

func main() {
	sol := Solution{}

	tests := []struct {
		nums   []int
		wanted int
	}{
		{[]int{3, 4, 5, 1, 2}, 1},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0},
		{[]int{11, 13, 15, 17}, 11},
	}

	for i, t := range tests {
		fmt.Println("\nTest", i+1)

		printResult("Brute", sol.brute(t.nums), t.wanted)
		printResult("Best", sol.best(t.nums), t.wanted)
		printResult("Optimal", sol.optimal(t.nums), t.wanted)
	}
}
