// Jump Game II
// https://neetcode.io/problems/jump-game-ii

func jump(nums []int) int {

   jumps := 0
   curend := 0
   nextend := 0   
   
   for i:=0; i< len(nums)-1; i++{
       
       nextend = max(nextend, i + nums[i])
       
       if i == curend {
           if curend == nextend{
               return -1
               }
               
           jumps++
           curend = nextend
           }
       }
       
    return jumps
}