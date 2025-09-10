package arr

import (
	"fmt"
	"testing"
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
// 归并排序
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	i, j := 0, 0
	n, m := len(nums1), len(nums2)
	res := make([]int, 0, n+m)

	for i < n && j < m {
		if nums1[i] <= nums2[j] { // 用 <= 保持稳定性
			res = append(res, nums1[i])
			i++
		} else {
			res = append(res, nums2[j])
			j++
		}
	}
	// 把剩余段接上
	if i < n {
		res = append(res, nums1[i:]...)
	}
	if j < m {
		res = append(res, nums2[j:]...)
	}
	if len(res)%2 == 0 {
		// 偶数：int / int 等于 int
		return float64(res[len(res)/2-1]+res[len(res)/2]) / 2
	} else {
		// 奇数
		return float64(res[len(res)/2])
	}
}

func TestName(t *testing.T) {
	ints := []int{1, 3, 4}
	fmt.Println(len(ints))              // 3
	fmt.Println(len(ints) / 2)          // 1
	fmt.Println(float64(len(ints) / 2)) // 1.0
	fmt.Println(ints[len(ints)/2])      // 3
}
