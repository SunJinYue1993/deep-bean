package array_and_linkedlist

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

/**
 * 🔥单向链表插入元素：涉及一个指针的赋值、一个指针的修改
 * 🔥双向链表插入元素：涉及两个指针的赋值、两个指针的修改
 */
func Test_ListNode(t *testing.T) {
	n0 := NewListNode(0)
	n1 := NewListNode(1)
	n2 := NewListNode(2)
	n3 := NewListNode(3)
	n4 := NewListNode(4)

	// 构建节点之间的引用
	n0.Next = n1
	n1.Next = n2
	n2.Next = n3
	n3.Next = n4

	/* 插入节点 n2 后 插入 p */
	t.Run("test_insert", func(t *testing.T) {
		p := NewListNode(600)
		// first init new node
		next := n2.Next
		p.Next = next
		// update old node 指针
		n2.Next = p
		PrintLinkedList(n0)
	})
	/* 删除节点  n2 */
	t.Run("test_del", func(t *testing.T) {
		node := n2.Next
		n1.Next = node
		PrintLinkedList(n0)
	})
	/* 访问节点 */
	t.Run("test_access", func(t *testing.T) {
		index := 2
		node := n0
		for i := 0; i <= index; i++ {
			node = node.Next
		}
		fmt.Println(node.Val)
	})
	/* 查找节点 */
	t.Run("test_find", func(t *testing.T) {
		//target := 2
	})
}

// PrintLinkedList 打印链表
func PrintLinkedList(node *ListNode) {
	if node == nil {
		return
	}
	var builder strings.Builder
	for node.Next != nil {
		builder.WriteString(strconv.Itoa(node.Val) + " -> ")
		node = node.Next
	}
	builder.WriteString(strconv.Itoa(node.Val))
	fmt.Println(builder.String())
}
