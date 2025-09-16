package arr

import (
	"fmt"
	"testing"
)

/*
26. 删除有序数组中的重复项
*/
func removeDuplicates(nums []int) int {
	l := 1
	for i := 1; i <= len(nums)-1; i++ {
		if nums[i] > nums[i-1] {
			nums[l] = nums[i]
			l++
		}
	}
	return l
}

func Test_removeDuplicates(t *testing.T) {
	nums := []int{1, 1, 2}
	fmt.Println("target", removeDuplicates(nums))
}
