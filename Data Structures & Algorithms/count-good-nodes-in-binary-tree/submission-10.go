/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    if root == nil { 
		return 0
	}
	var dfs func(int, *TreeNode) int
	dfs = func(maxVal int, node *TreeNode) int { 
		if node == nil { 
			return 0
		}
		res := 0

		if node.Val >= maxVal { 
			res = 1
			maxVal = node.Val
		}
		res += dfs(maxVal, node.Left)
		res += dfs(maxVal, node.Right)
		return res
	}
	

	return dfs(root.Val, root)
}
