package arr

// 给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target  的那 两个 整数，并返回它们的数组下标。
// 你可以假设每种输入只会对应一个答案，并且你不能使用两次相同的元素。
// 8min
func twoSum(nums []int, target int) []int {
	idx1 := 0
	idx2 := 0
	for i := 0; i <= len(nums)-1; i++ {
		if i == len(nums)-1 {
			break
		}
		for j := i + 1; j <= len(nums)-1; j++ {
			if nums[i]+nums[j] == target {
				idx1 = i
				idx2 = j
				return []int{idx1, idx2}
			}
		}
	}
	return []int{idx1, idx2}
}
