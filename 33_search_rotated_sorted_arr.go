/*
There is an integer array nums sorted in ascending order (with distinct values).

Prior to being passed to your function, nums is possibly left rotated at an unknown index k (1 <= k < nums.length) such that the resulting array is [nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]] (0-indexed). For example, [0,1,2,4,5,6,7] might be left rotated by 3 indices and become [4,5,6,7,0,1,2].

Given the array nums after the possible rotation and an integer target, return the index of target if it is in nums, or -1 if it is not in nums.

You must write an algorithm with O(log n) runtime complexity.


Example 1:
Input: nums = [4,5,6,7,0,1,2], target = 0
Output: 4

Example 2:
Input: nums = [4,5,6,7,0,1,2], target = 3
Output: -1

Example 3:
Input: nums = [1], target = 0
Output: -1
*/

package main

import (
	"fmt"
)

type Solution struct{}

// Time Complexity : O(n)
// check every element
func (s Solution) brute(nums []int, target int) int {
	for i, v := range nums {
		if v == target {
			return i
		}
	}
	return -1
}

// Time Complexity : O(log n)
// two passes : find the smallest element, then search one side
func (s Solution) best(nums []int, target int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}

	lo, hi := 0, n-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	pivot := lo

	if target >= nums[pivot] && target <= nums[n-1] {
		lo, hi = pivot, n-1
	} else {
		lo, hi = 0, pivot-1
	}

	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

// Time Complexity : O(log n)
// one half around mid is always sorted
func (s Solution) optimal(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[lo] <= nums[mid] {
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1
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
		target int
		want   int
	}{
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0, 4},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 3, -1},
		{[]int{1}, 0, -1},
	}

	for i, t := range tests {
		fmt.Println("Test", i+1)
		printResult("Brute", sol.brute(t.nums, t.target), t.want)
		printResult("Best", sol.best(t.nums, t.target), t.want)
		printResult("Optimal", sol.optimal(t.nums, t.target), t.want)
	}
}
