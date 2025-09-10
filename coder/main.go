package main

import (
	"fmt"
)

/*
*
4. 寻找两个正序数组的中位数
给定两个大小分别为 m 和 n 的正序（从小到大）数组 nums1 和 nums2。请你找出并返回这两个正序数组的 中位数 。
算法的时间复杂度应该为 O(log (m+n))

示例 1：
输入：nums1 = [1,3], nums2 = [2]
输出：2.00000
解释：合并数组 = [1,2,3] ，中位数 2
示例 2：

输入：nums1 = [1,2], nums2 = [3,4]
输出：2.50000
解释：合并数组 = [1,2,3,4] ，中位数 (2 + 3) / 2 = 2.5
*/
func main() {
	nums := []string{"flower", "flow", "flight"}
	fmt.Println(longestCommonPrefix(nums))
}

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	perv := strs[0]
	for i := 1; i <= len(strs)-1; i++ {
		perv = getPerv(perv, strs[i])
	}
	return perv
}

func getPerv(perv string, s string) string {
	index := 0
	length := min(len(perv), len(s)) - 1
	for index <= length && perv[index] == s[index] {
		index++
	}
	return perv[:index]
}
