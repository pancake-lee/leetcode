/*
 * @lc app=leetcode.cn id=3 lang=golang
 *
 * [3] 无重复字符的最长子串
 */
package main

// @lc code=start
func lengthOfLongestSubstring(s string) int {
	// 性能更好：记录遍历到的每个字符的位置，通过“map记录的字符位置”和“sPos”对比作为重复判断
	// 这样charPosMap一直添加元素即可，免去了重置map的操作
	if len(s) == 0 {
		return 0
	}
	runes := []rune(s)

	var sPos = 0
	var ePos = 1
	var maxLen int
	charPosMap := make(map[rune]int)
	charPosMap[runes[sPos]] = sPos
	for ; ePos < len(runes); ePos++ {
		if curPos, ok := charPosMap[runes[ePos]]; ok && curPos >= sPos {
			// 刷新长度，刷新子串
			l := ePos - sPos
			if l > maxLen {
				maxLen = l
			}
			sPos = curPos + 1
		}
		charPosMap[runes[ePos]] = ePos
	}
	if ePos-sPos > maxLen {
		maxLen = ePos - sPos
	}
	return maxLen
}

// @lc code=end

func lengthOfLongestSubstring2(s string) int {
	// 性能稍差的问题点，来自于重复字段的判断和sPos的修改
	// 下面的实现是“根据map是否有该字符”作为判断，“修改sPos并且清空map”为修改成本
	// 另外也可以添加外层循环sPos++然后delete，性能和上面说的差不多

	if len(s) == 0 {
		return 0
	}
	runes := []rune(s)

	var sPos = 0
	var ePos = 1
	var maxLen int
	charPosMap := make(map[rune]int)
	charPosMap[runes[sPos]] = sPos
	for ; ePos < len(runes); ePos++ {
		if curPos, ok := charPosMap[runes[ePos]]; ok { //出现重复
			// 刷新长度，刷新子串
			l := ePos - sPos
			if l > maxLen {
				maxLen = l
			}
			clear(charPosMap)
			sPos = curPos + 1
			for i := sPos; i <= ePos; i++ {
				charPosMap[runes[i]] = i
			}
		} else {
			charPosMap[runes[ePos]] = ePos
		}
	}
	l := ePos - sPos
	if l > maxLen {
		maxLen = l
	}
	return maxLen
}

// 错误的思路
// Testcase
// "bwf"
// Answer
// 2
// Expected Answer
// 3
func lengthOfLongestSubstring1(s string) int {
	// 记录所有重复字符的间隔，找到最大间隔
	distanceMap := make(map[rune]int)
	lastPosMap := make(map[rune]int)
	for i, c := range s {
		if p, ok := lastPosMap[c]; ok {
			dis := i - p
			if d, ok := distanceMap[c]; ok {
				if dis > d {
					distanceMap[c] = dis
				}
			} else {
				distanceMap[c] = dis
			}
		} else {
			distanceMap[c] = i + 1 // 第一次出现
		}
		lastPosMap[c] = i
	}
	for c, p := range lastPosMap {
		if d, ok := distanceMap[c]; ok {
			dis := len(s) - p // 最后一次出现
			if dis > d {
				distanceMap[c] = dis
			}
		}
	}

	var minDis int
	for _, d := range distanceMap {
		if minDis == 0 || d < minDis {
			minDis = d
		}
	}
	return minDis
}
