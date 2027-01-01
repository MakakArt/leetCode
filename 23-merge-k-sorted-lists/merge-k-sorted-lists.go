/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func mergeKLists(lists []*ListNode) *ListNode {
    if len(lists) == 0 {
        return nil
    }
    result := &ListNode{}
    head := result
    m := -1
    for {
        m = -1
        for i := 0; i < len(lists); i++ {
            if lists[i] == nil {
                lists = append(lists[:i], lists[i:]...)
                continue
            }
            if m < 0 || lists[i].Val < lists[m].Val {
                m = i
            }
        }
        if m == -1 {
            break
        } else {
            head.Next = lists[m]
            lists[m] = lists[m].Next
            head = head.Next
        }
    }
    return result.Next
}