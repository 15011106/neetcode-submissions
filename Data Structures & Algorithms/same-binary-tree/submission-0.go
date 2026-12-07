// Same Binary Tree
// https://neetcode.io/problems/same-binary-tree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSameTree(p *TreeNode, q *TreeNode) bool {
    
    var dfs func(p *TreeNode, q *TreeNode) bool
    
    dfs = func(p *TreeNode, q *TreeNode) bool{
        
            if p == nil && q == nil{
                return true
                }
                
            if p == nil || q == nil{
                return false
                }
                
            return p.Val == q.Val && dfs(p.Left,q.Left) && dfs(p.Right, q.Right)
        } 
    
    return dfs(p,q)
}