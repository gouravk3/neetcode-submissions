/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
    var prev *ListNode
	curr := head

	for curr != nil {
		newNode := curr.Next //null

		curr.Next = prev // n1
		prev = curr // n2
		curr = newNode // null
	}

	return prev
}

// head
// |
// n1 -> n2 -> null
// |
// curr

// null <- n1 <- n2 -> null // curr = n2 // prev n1
// // 
// rn1 <- rn2 <- rn3