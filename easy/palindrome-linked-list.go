package easy

// https://leetcode.cn/problems/palindrome-linked-list

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func isPalindromeLinkedList(head *ListNode) bool {
    var list []int
    for head != nil {
        list = append(list, head.Val)
        head = head.Next
    }
    left := 0
    right := len(list) - 1
    for left <= right {
        if list[right] != list[left] {
            return false
        }
        right--
        left++
    }
    return true
}