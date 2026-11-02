// Swim in Rising Water
// https://neetcode.io/problems/swim-in-rising-water

func swimInWater(grid [][]int) int {
    
    dist := make([][]int, len(grid))
    
    for i:=0; i<len(grid);i++{
        dist[i] = make([]int,len(grid[i]))
        for j:=0; j<len(grid[i]);j++{
            dist[i][j] = 1<<62
            }
        }
        
    dist[0][0] = grid[0][0]
    mh := minHeap{}
    heap.Init(&mh)
    heap.Push(&mh, water{grid[0][0], 0, 0})
    nextIteration := [][]int{{0,1},{0,-1},{1,0},{-1,0}}
    
    for mh.Len() > 0{
        
        cur := heap.Pop(&mh).(water)
        if cur.depth > dist[cur.r][cur.c]{
            continue
            }
        if cur.r == len(grid)-1 && cur.c == len(grid)-1{
            
            return cur.depth
            }
        
        for i:=0; i<len(nextIteration); i++{
            nr := cur.r + nextIteration[i][0]
            nc := cur.c + nextIteration[i][1]
            
            if nr < 0 || nc < 0 || nr > len(grid)-1 || nc > len(grid)-1{
                continue
                }
            
            tempCost := max(grid[nr][nc],cur.depth)
            if tempCost < dist[nr][nc]{
                dist[nr][nc] = tempCost
                heap.Push(&mh, water{depth:tempCost, r:nr, c:nc})
                } 
            }
        }
        
        
        return -1 
}

type water struct{
    depth int
    r,c int
    }
    
type minHeap []water

func (m minHeap)Less(i,j int) bool{
    return m[i].depth < m[j].depth
    }
    
func (m minHeap)Len() int{
    return len(m)
    }
    
func (m minHeap)Swap(i, j int){
    m[i], m[j] = m[j], m[i]
    }
    
func (m *minHeap)Pop() any{
    old := *m
    l := len(old)
    item := old[l-1]
    *m = old[:l-1]
    
    return item
    }
    
func (m *minHeap)Push(x any){
    *m = append(*m, x.(water))
    }