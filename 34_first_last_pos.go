/*
Given an array of integers nums sorted in non-decreasing order, find the starting and ending position of a given target value.

If target is not found in the array, return [-1, -1].

You must write an algorithm with O(log n) runtime complexity.

Example 1:
Input: nums = [5,7,7,8,8,10], target = 8
Output: [3,4]

Example 2:
Input: nums = [5,7,7,8,8,10], target = 6
Output: [-1,-1]

Example 3:
Input: nums = [], target = 0
Output: [-1,-1]
*/

package main

import (
	"fmt"
	"slices"
)

type Solution struct{}

// Time Complexity : O(n) , Space Complexity : O(1)
func (s Solution) brute(nums []int, target int) []int {
	result := []int{-1, -1}
	if len(nums) == 0 {
		return result
	}
	for index, value := range nums {
		if value == target {
			if result[0] == -1 {
				result[0] = index
			}
			result[1] = index
		}
	}
	return result
}

// Time Complexity : O(log n + k) , Space Complexity : O(1)
func (s Solution) best(nums []int, target int) []int {
	lo, hi := 0, len(nums)-1
	found := -1

	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			found = mid
			break
		} else if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	if found == -1 {
		return []int{-1, -1}
	}

	left, right := found, found

	for left-1 >= 0 && nums[left-1] == target {
		left--
	}
	for right+1 < len(nums) && nums[right+1] == target {
		right++
	}

	return []int{left, right}
}

// Time Complexity : O(log n) , Space Complexity : O(1)
func (s Solution) optimal(nums []int, target int) []int {
	first := findBound(nums, target, true)
	if first == -1 {
		return []int{-1, -1}
	}
	last := findBound(nums, target, false)
	return []int{first, last}
}

func findBound(nums []int, target int, findFirst bool) int {
	lo, hi := 0, len(nums)-1
	bound := -1

	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			bound = mid
			if findFirst {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	return bound
}

// Helper: Print result
func printResult(label string, got, want []int) {
	if slices.Equal(got, want) {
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
		wanted []int
	}{
		{[]int{5, 7, 7, 8, 8, 10}, 8, []int{3, 4}},
		{[]int{5, 7, 7, 8, 8, 10}, 6, []int{-1, -1}},
		{[]int{}, 0, []int{-1, -1}},
	}

	for i, t := range tests {
		fmt.Println("\nTest", i+1)

		printResult("Brute", sol.brute(t.nums, t.target), t.wanted)
		printResult("Best", sol.best(t.nums, t.target), t.wanted)
		printResult("Optimal", sol.optimal(t.nums, t.target), t.wanted)
	}
}
