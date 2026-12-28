/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
    var dummy *ListNode
	curr := head 

	for curr != nil {
		newNode := curr.Next
		curr.Next = dummy
		dummy = curr
		curr = newNode
	}

	return dummy
}
