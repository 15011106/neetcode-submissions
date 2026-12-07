// Kth Largest Element in an Array
// https://neetcode.io/problems/kth-largest-element-in-an-array

func findKthLargest(nums []int, k int) int {

        h := pq(nums)
        heap.Init(&h)
        
        var ans int
        for i:=0; i<k ;i++{
            ans = heap.Pop(&h).(int)
            }
    
    return ans
    
}

type pq []int

func (q pq) Len() int {
    return len(q)
}

func (q pq) Less(i, j int) bool {
    return q[i] > q[j]
}

func (q pq) Swap(i, j int) {
    q[i], q[j] = q[j], q[i]
}

func (q *pq) Push(x any) {
    *q = append(*q, x.(int))
}

func (q *pq) Pop() any {

    old := *q
    l := len(old)

    item := old[l-1]
    *q = old[:l-1]

    return item
}