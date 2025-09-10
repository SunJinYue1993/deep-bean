package arr

// 给定一个排序数组和一个目标值，在数组中找到目标值，并返回其索引。如果目标值不存在于数组中，返回它将会被按顺序插入的位置。
// 请必须使用时间复杂度为 O(log n) 的算法。
// 20min
func searchInsert(nums []int, target int) int {
	targetInx := 0
	for i := 0; i <= len(nums)-1; i++ {
		if nums[i] == target {
			targetInx = i
			return targetInx
		}
		if nums[i] > target {
			targetInx = i
			return targetInx
		}
	}
	targetInx = len(nums)
	return targetInx
}
