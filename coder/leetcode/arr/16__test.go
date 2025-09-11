package arr

import (
	"fmt"
	"math"
	"sort"
	"testing"
)

/*
 16. 最接近的三数之和

给你一个长度为 n 的整数数组 nums 和 一个目标值 target。请你从 nums 中选出三个整数，使它们的和与 target 最接近。
返回这三个数的和。
假定每组输入只存在恰好一个解。

📌应用：
*/
func threeSumClosest(nums []int, target int) int {
	curr := 0
	best := math.MaxInt64
	update := func(curr int, best int, target int) int {
		if math.Abs(float64(curr-target)) < math.Abs(float64(best-target)) {
			return curr
		} else {
			return best
		}
	}
	sort.Ints(nums)

	for a := 0; a <= len(nums)-3; a++ {
		c := len(nums) - 1
		b := a + 1
		if b == c {
			continue
		}
		for b < c {
			curr = nums[a] + nums[b] + nums[c]
			best = update(curr, best, target)
			if curr > target {
				c--
			} else if curr == target {
				return curr
			} else {
				b++
			}
		}
	}
	return best
}

func Test_threeSumClosest(t *testing.T) {
	nums := []int{-1, 2, 1, -4}
	fmt.Println("target", threeSumClosest(nums, 1))
}
