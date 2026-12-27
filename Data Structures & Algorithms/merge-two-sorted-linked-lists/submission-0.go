/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    dummy := &ListNode{Next: list1}
    prev := dummy

    for list1 != nil && list2 != nil {
        if list1.Val <= list2.Val {
            prev = list1
            list1 = list1.Next
        } else {
            next := list2.Next
            prev.Next = list2
            list2.Next = list1
            prev = list2
            list2 = next
        }
    }

    if list1 == nil {
        prev.Next = list2
    }

    return dummy.Next
}
