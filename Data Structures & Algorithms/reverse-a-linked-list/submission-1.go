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


// 0 <- 1 <- 2 <- 3 <- null
// newNode = 1 <- 2 <- 3 <- null
// curr {0, null}

// n1 <- n2 <- null
// curr = n1

