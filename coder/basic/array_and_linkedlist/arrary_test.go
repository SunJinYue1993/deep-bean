package array_and_linkedlist

import (
	"fmt"
	"math/rand"
	"testing"
)

/**
 * 🔥数组插入删除需要移动元素🔥
 */
/* 随机访问 */
func Test_randomAccess(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	randIdx := rand.Intn(len(nums) - 1)
	fmt.Println("nums[", randIdx, "] =", nums[randIdx])
}

/* 长度扩展 */
func Test_extend(t *testing.T) {
	arr := [5]int{1, 3, 2, 5, 4}
	slice := make([]int, len(arr), len(arr)+1)
	for i := 0; i <= len(arr)-1; i++ {
		slice[i] = arr[i]
	}
	// 打印slice的容量和长度
	fmt.Println(slice)
	fmt.Println("slice len:", len(slice), "slice cap:", cap(slice))
}

/* 插入元素 */
func Test_insert(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	nums = append(nums, 0)
	indexer := 2
	indexerVal := 100
	for i := len(nums) - 1; i > indexer; i-- {
		nums[i] = nums[i-1]
	}
	nums[indexer] = indexerVal
	fmt.Println(nums)
}
func Test_insert_api(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	nums = append(nums, 0)
	i, v := 1, 200
	copy(nums[i+1:], nums[i:])
	nums[i] = v
	fmt.Println(nums)
}

/* 删除元素 */
func Test_del(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	nums = append(nums, 0)
	indexer := 2
	for i := indexer; i < len(nums)-1; i++ {
		nums[i] = nums[i+1]
	}
	fmt.Println(nums)
}

/* 遍历数组 */
func Test_traverse(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	for i, num := range nums {
		fmt.Println("index: ", i, "value: ", num)
	}
}

/* 查询元素 */
func Test_find(t *testing.T) {
	target := 0
	nums := []int{1, 3, 2, 5, 4}
	for i := 0; i <= len(nums)-1; i++ {
		if nums[i] == target {
			fmt.Println("index: ", i, "value: ", nums[i])
		}
	}
}
