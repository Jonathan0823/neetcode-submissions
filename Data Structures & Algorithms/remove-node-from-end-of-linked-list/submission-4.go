/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    dummy :=  &ListNode{}
	dummy.Next = head
	slow, fast := dummy, head
	for i := 0; i < n; i++ { 
		fast = fast.Next
	}

	for fast != nil { 
		slow, fast = slow.Next, fast.Next
	}

	slow.Next = slow.Next.Next
	return dummy.Next
}
