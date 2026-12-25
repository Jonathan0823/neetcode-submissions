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
	cnt := 0
	var dfs func(int, *TreeNode)
	dfs = func(maxVal int, node *TreeNode) { 
		if node == nil { 
			return
		}

		if node.Val >= maxVal { 
			cnt++
			maxVal = node.Val
		}
		dfs(maxVal, node.Left)
		dfs(maxVal, node.Right)
	}
	dfs(root.Val, root)

	return cnt
}
