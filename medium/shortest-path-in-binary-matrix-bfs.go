package medium

// https://leetcode.cn/problems/shortest-path-in-binary-matrix
//
// 题目：在一个 n x n 的二进制矩阵 grid 中，0 表示空地，1 表示障碍。
//       每一步可以从当前格子走向「8 个方向」中相邻的任意一个空地
//       （上下左右 + 四个对角线）。求从左上角 (0,0) 到右下角 (n-1,n-1)
//       的最短路径长度（经过的格子数）；不存在则返回 -1。
//
// 思路（广度优先搜索 BFS）：
//   1. 把每个可走的格子看成图上的一个节点，两个相邻的空地之间连一条边。
//      因为每条边的「代价」都是 1，所以从起点出发做 BFS：
//      第一次到达终点时走过的步数，就一定是最短路径长度。
//   2. BFS 用队列实现：先从起点入队，每次取出队首格子，
//      检查它的 8 个邻居；把还没访问过的空地入队，并把步数 +1。
//   3. 为了避免走回头路、重复入队，访问过一个格子后立刻标记它。
//      这里直接把 grid[r][c] 改成 -1 作为「已访问」标记：
//      原来 0 表示空地、1 表示障碍，-1 表示来过了，一举两得，省去额外的 visited 数组。
//   4. 两个边界情况：
//      - 起点本身是障碍（grid[0][0] == 1），根本无法出发，直接返回 -1；
//      - 队列为空还没遇到终点，说明终点不可达，返回 -1。
//
// 复杂度：每个格子最多入队、出队一次，每次检查 8 个方向，
//         时间复杂度 O(n^2)；队列最多存放 O(n^2) 个格子，空间复杂度 O(n^2)。

// shortestPathBinaryMatrix 返回二进制矩阵中的最短路径（格子数），不可达时返回 -1。
func shortestPathBinaryMatrix(grid [][]int) int {
	n := len(grid)

	// 边界 1：起点是障碍，无法出发。
	if grid[0][0] == 1 {
		return -1
	}

	// 边界 2：只有一个格子，且它是空地，起点就是终点，路径长度为 1。
	if n == 1 {
		return 1
	}

	// 队列中的每个元素记录：所在位置 (row, col) 以及从起点走到这里的步数 steps。
	type node struct {
		row, col int
		steps    int
	}
	queue := []node{{row: 0, col: 0, steps: 1}}

	// 起点已经被「访问」，先标记，避免之后从别的方向又走回起点。
	grid[0][0] = -1

	// 8 个方向：先写行偏移，再写列偏移。
	// 前 4 个是上下左右，后 4 个是四个对角线。
	dirs := [8][2]int{
		{-1, 0}, {1, 0}, {0, -1}, {0, 1},
		{-1, -1}, {-1, 1}, {1, -1}, {1, 1},
	}

	// head 是队首指针：用切片模拟队列时，出队只移动 head，
	// 不用真的删除切片首元素（那样会导致整体搬移，效率低）。
	for head := 0; head < len(queue); head++ {
		cur := queue[head]

		// 遍历当前格子的 8 个邻居。
		for _, d := range dirs {
			nextRow, nextCol := cur.row+d[0], cur.col+d[1]

			// 邻居必须在矩阵范围内。
			if nextRow < 0 || nextRow >= n || nextCol < 0 || nextCol >= n {
				continue
			}
			// 邻居必须是没访问过的空地：grid 为 0 才代表可走。
			if grid[nextRow][nextCol] != 0 {
				continue
			}

			// 走到这个邻居，步数比当前多 1。
			nextSteps := cur.steps + 1

			// BFS 的性质：第一次扩展到终点时，步数就是最短的，直接返回。
			if nextRow == n-1 && nextCol == n-1 {
				return nextSteps
			}

			// 标记该格子已访问，并入队等待后续扩展。
			grid[nextRow][nextCol] = -1
			queue = append(queue, node{row: nextRow, col: nextCol, steps: nextSteps})
		}
	}

	// 整个可达区域都搜索完了仍没到终点：不可达。
	return -1
}
