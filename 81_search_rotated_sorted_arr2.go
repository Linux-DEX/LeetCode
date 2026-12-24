/*
There is an integer array nums sorted in non-decreasing order (not necessarily with distinct values).

Before being passed to your function, nums is rotated at an unknown pivot index k (0 <= k < nums.length) such that the resulting array is [nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]] (0-indexed). For example, [0,1,2,4,4,4,5,6,6,7] might be rotated at pivot index 5 and become [4,5,6,6,7,0,1,2,4,4].

Given the array nums after the rotation and an integer target, return true if target is in nums, or false if it is not in nums.

You must decrease the overall operation steps as much as possible.

Example 1:
Input: nums = [2,5,6,0,0,1,2], target = 0
Output: true

Example 2:
Input: nums = [2,5,6,0,0,1,2], target = 3
Output: false
*/

package main

import (
	"fmt"
)

type Solution struct{}

// Time Complexity : O(n) , Space Complexity : O(1)
func (s Solution) brute(nums []int, target int) bool {
	for _, val := range nums {
		if val == target {
			return true
		}
	}
	return false
}

// Time Complexity : O(n) , Space Complexity : O(1)
func (s Solution) best(nums []int, target int) bool {
	left, right := 0, len(nums)-1
	for left <= right {
		if nums[left] == target || nums[right] == target {
			return true
		}
		left++
		right--
	}

	return false
}

// Time Complexity : O(log n) , Space Complexity : O(1)
func (s Solution) optimal(nums []int, target int) bool {
	left, right := 0, len(nums)-1

	for left <= right {
		mid := (left + right) / 2
		if nums[mid] == target {
			return true
		}

		if nums[left] == nums[mid] && nums[mid] == nums[right] {
			left++
			right--
			continue
		}

		if nums[left] <= nums[mid] {
			if nums[left] <= target && target < nums[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else {
			if nums[mid] < target && target <= nums[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return false
}

// Helper: Print result
func printResult(label string, got, want bool) {
	if got == want {
		fmt.Printf("%s : %t (Ok)\n", label, got)
	} else {
		fmt.Printf("%s : Mismatch, got %t, want %t\n", label, got, want)
	}
}

func main() {
	sol := Solution{}

	tests := []struct {
		nums   []int
		target int
		want   bool
	}{
		{[]int{2, 5, 6, 0, 0, 1, 2}, 0, true},
		{[]int{2, 5, 6, 0, 0, 1, 2}, 3, false},
	}

	for i, t := range tests {
		fmt.Println("\nTest", i+1)
		printResult("Brute", sol.brute(t.nums, t.target), t.want)
		printResult("Best", sol.best(t.nums, t.target), t.want)
		printResult("Optimal", sol.optimal(t.nums, t.target), t.want)
	}
}
