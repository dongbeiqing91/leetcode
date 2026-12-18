package medium

// https://leetcode.cn/problems/diameter-of-binary-tree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
// 直径 = 任意两个节点之间最长路径的【边数】（只有一个节点时为 0）。
//
// 核心思路：
// 任意一条路径都有一个"最高点"（即路径两端的最近公共祖先）。站在那个节点看，
// 路径 = 左子树里最深的一条链 + 右子树里最深的一条链。
// 所以对每个节点算出左右高度，用「左 + 右」更新答案，遍历完取到的最大值就是直径。
//
// 注意 maxDepth 同时干了两件不同的事，千万不要混在一起：
//   1. 更新 maxD：求【直径】，左右两边【相加】（一条横穿当前节点的路径）
//   2. 返回值：求【高度】，左右只挑深的一边【再 +1】（交给父节点继续用）
func diameterOfBinaryTree(root *TreeNode) int {
	var maxD int
	// maxD 必须传指针：Go 里 int 是值传递，递归函数想改写外层的 maxD 只能传指针
	// （用闭包捕获变量也可以，效果一样）
	maxDepth(root, &maxD)
	return maxD
}

// maxDepth 返回"以 root 为根，往下最长的一条链有多少个节点"。
//
// 这个数同时等于"从 root 的父节点走到这棵子树最深处的边数"：
// 链的节点数比内部边数多 1，而"父 -> 子"那条边刚好把这个 1 补上。
// 正因为这两个数相等，下面才能直接把 leftMax / rightMax 当边数来相加。
func maxDepth(root *TreeNode, maxD *int) int {
	if root == nil {
		// 空树高度为 0。配合下面的 1+max(...)，边数的计算刚好对齐：
		// 叶子返回 1，父节点到叶子的距离也正是 1 条边
		return 0
	}

	// 后序遍历：先算左右子树，拿到它们的高度后当前节点才能计算
	leftMax := maxDepth(root.Left, maxD)
	rightMax := maxDepth(root.Right, maxD)

	// 【求直径】经过当前节点的最长路径 = 左链 + 右链。
	// 路径必须穿过当前节点，所以两边都要；只有一侧时另一侧是 0，公式依然成立。
	// 单节点就是 0+0=0，符合"直径按边数算"的定义。
	*maxD = max(*maxD, leftMax+rightMax)

	// 【求高度】从当前节点往下走，只能选一条链，所以取 max 而不是相加；
	// +1 是把当前节点自己算进去（"我这一层 + 我下面最长的一段"）。
	// 若不 +1，父节点拿到的高度会少算一层，直径结果也会跟着偏小。
	return 1 + max(leftMax, rightMax)
}
