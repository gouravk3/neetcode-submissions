/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}
    slow := head
	fast := head.Next

	for slow != nil && fast != nil {
		if slow == fast {
			return true
		}

		if slow.Next == nil || fast.Next == nil || fast.Next.Next == nil {
			return false
		}
		slow = slow.Next
		fast = fast.Next.Next
	}

	return false
}
