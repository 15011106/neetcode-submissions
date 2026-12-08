// Network Delay Time
// https://neetcode.io/problems/network-delay-time

func networkDelayTime(times [][]int, n int, k int) int {
    

    dist := make([]int, n+1)
    graph := make([][]node, n+1)
    
    for i:=0; i<len(times); i++{
        s := times[i][0]
        d := times[i][1]
        w := times[i][2]
        
        graph[s] = append(graph[s], node{dst : d,weight : w})        
        }
        
    for i:=0; i<=n ;i++{
        dist[i] = 1<<61
        }
        
    dist[k] = 0        
    
    p := &pq{}
    heap.Init(p)
    heap.Push(p, node{k, 0})
        
    for p.Len() > 0{
        
        cur := heap.Pop(p).(node)
        
        for _,next := range graph[cur.dst]{
    
            if dist[cur.dst] + next.weight >= dist[next.dst]{
                continue
            }
        
            dist[next.dst] = dist[cur.dst] + next.weight
            heap.Push(p, node{next.dst, dist[next.dst]}) 
        
        }
    }
    ans := 0
    for i:=1 ;i<=n ;i++{
        if dist[i] == 1<<61{
            return -1
            }
        if dist[i] > ans{
            ans = dist[i]
            }
        }
        
        return ans
}

type pq []node
type node struct{
    dst int
    weight int
    }

func (p pq) Less (i, j int) bool{
    return p[i].weight < p[j].weight
    }
func (p pq) Len () int{
    return len(p)
    }
func (p pq) Swap (i, j int){
    p[i],p[j] = p[j],p[i]
    }
func (p *pq) Pop () any{
    old := *p
    l := len(old)
    item := old[l-1]
    *p = old[:l-1]
    
    return item
    }
func (p *pq) Push(x any){
    *p = append(*p, x.(node))
    }