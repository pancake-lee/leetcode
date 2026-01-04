/*
 * @lc app=leetcode.cn id=2 lang=golang
 *
 * [2] 两数相加
 */

package main

// Definition for singly-linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

// @lc code=start

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	curNode := new(ListNode)
	ret := curNode
	var add int
	for l1 != nil || l2 != nil {
		var v1, v2 int
		if l1 != nil {
			v1 = l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			v2 = l2.Val
			l2 = l2.Next
		}
		sum := v1 + v2 + add
		if sum >= 10 {
			sum = sum - 10
			add = 1
		} else {
			add = 0
		}
		curNode.Next = &ListNode{Val: sum}
		curNode = curNode.Next
	}
	if add == 1 {
		curNode.Next = &ListNode{Val: 1}
	}
	return ret.Next
}

// @lc code=end
