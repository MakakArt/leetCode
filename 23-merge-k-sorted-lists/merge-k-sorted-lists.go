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
    var done bool
    for !done {
        done = true
        var m *int
        for i := 0; i < len(lists); i++ {
            if lists[i] == nil {
                continue
            }
            done = false
            if m == nil || lists[i].Val < lists[*m].Val {
                m = &i
            }
        }
        if !done {
            head.Next = lists[*m]
            lists[*m] = lists[*m].Next
            head = head.Next
        }
    }
    return result.Next
}