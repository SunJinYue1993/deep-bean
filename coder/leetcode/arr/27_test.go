package arr

import (
	"fmt"
	"testing"
)

/*
27. 移除元素
*/
func removeElement(nums []int, val int) int {
	a := 0
	for i := 0; i <= len(nums)-1; i++ {
		if nums[i] == val {
			continue
		} else {
			nums[a] = nums[i]
			a++
		}
	}
	return a
}

func Test_removeElement(t *testing.T) {
	nums := []int{3, 2, 2, 3}
	fmt.Println("target", removeElement(nums, 3))
}
