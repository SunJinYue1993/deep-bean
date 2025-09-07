package str

// 11. 盛最多水的容器
/**
给定一个长度为 n 的整数数组 height 。有 n 条垂线，第 i 条线的两个端点是 (i, 0) 和 (i, height[i]) 。
找出其中的两条线，使得它们与 x 轴共同构成的容器可以容纳最多的水。
返回容器可以储存的最大水量。
说明：你不能倾斜容器。
*/
// 双指针
func maxArea1(height []int) int {
	maxWater := 0
	left, right := 0, len(height)-1
	for {
		if height[left] < height[right] {
			currWater := (right - left) * height[left]
			maxWater = max(maxWater, currWater)
			left++
		} else {
			currWater := (right - left) * height[right]
			maxWater = max(maxWater, currWater)
			right--
		}
		if left == right {
			break
		}
	}
	return maxWater
}

// 穷举法
func maxArea2(height []int) int {
	tempCap := 0
	maxWater := 0
	for i := 0; i <= len(height)-1; i++ {
		if i == len(height)-1 {
			break
		}
		for j := i + 1; j <= len(height)-1; j++ {
			x := j - i
			y := min(height[i], height[j])
			maxWater = x * y
			if maxWater > tempCap {
				tempCap = maxWater
			}
		}
	}
	return tempCap
}

/**
| 算法             | 时间复杂度    | 空间复杂度  | 适用规模   | 备注                  |
| -------------- | -------- | ------ | ------ | ------------------- |
| 暴力法 `maxArea2` | `O(n^2)` | `O(1)` | 仅小规模数据 | 枚举全部 `(i,j)` 对      |
| 双指针 `maxArea1` | `O(n)`   | `O(1)` | 大规模数据  | 每轮移动一个指针，最多 `n-1` 轮 |
*/
