package arr

import (
	"fmt"
	"testing"
)

/*
 14. 最长公共前缀
    编写一个函数来查找字符串数组中的最长公共前缀。
    如果不存在公共前缀，返回空字符串 ""。

📌应用：
文件前缀相同、git前缀相同、url相同组合
🚩横向扫描
*/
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

func Test_longestCommonPrefix(t *testing.T) {
	nums := []string{"flower", "flow", "flight"}
	fmt.Println(longestCommonPrefix(nums))
}
