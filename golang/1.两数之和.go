/*
 * @lc app=leetcode.cn id=1 lang=golang
 *
 * [1] 两数之和
 */
package main

// @lc code=start
func twoSum(nums []int, target int) []int {
	numSet := make(map[int]int)
	for i, n := range nums {
		numSet[n] = i
	}
	for i, n := range nums {
		if j, ok := numSet[target-n]; ok && i != j {
			return []int{i, j}
		}
	}
	return []int{}
}

// @lc code=end

func twoSum1(nums []int, target int) []int {
	for i := 0; i < len(nums)-1; i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return []int{}
}
