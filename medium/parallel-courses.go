package medium

// https://leetcode.cn/problems/parallel-courses/description/
//
// 题目：有 n 门课程，编号 1 ~ n。relations[i] = [prev, next] 表示
//       要学 next，必须先学完 prev。每个学期可以学任意多门课，
//       但只有「所有先修课都在之前的学期学完」的课程才能学。
//       求学完全部课程的最少学期数；若有环导致无法学完，返回 -1。
//
// 思路（拓扑排序 + 广度优先搜索 BFS，逐层剥离）：
//   1. 建模成有向图：课程是节点，先修关系 prev -> next 是一条有向边。
//      「一门课现在能学」等价于「它的入度为 0」——没有未完成的先修课。
//   2. 用邻接表 graph 记录每门课的「后继课程」（学完它之后能解锁哪些课），
//      用 indeg 记录每门课还有几门先修课没学完（即入度）。
//   3. 把所有入度为 0 的课程入队：它们没有先修课，第一学期就能学。
//   4. 一层 BFS = 一个学期：
//      把当前队列里的课程（即本学期要学的课）全部取出；
//      每学完一门课，就把它的所有后继课程的入度减 1；
//      某门后继课入度减到 0，说明它的先修课全学完了，下一学期能学，入队。
//      处理完这一层，学期数 +1。
//   5. 为什么层数就是最少学期数：一门课最早能在第几学期学，取决于它
//      所有先修课中最晚学完的那门（即最长依赖链）。BFS 逐层推进，
//      正好算出每门课的最早可学学期，最终层数就是答案。
//   6. 如果学完的课程数不足 n，说明剩下的课程互相依赖形成环，
//      它们的入度永远降不到 0，无法完成，返回 -1。
//
// 复杂度：设课程数 n，先修关系数 m。
//         每门课最多入队、出队一次，每条边最多检查一次，时间复杂度 O(n + m)；
//         邻接表、入度数组和队列的空间复杂度 O(n + m)。

// minimumSemesters 返回学完全部课程所需的最少学期数；无法完成时返回 -1。
func minimumSemesters(n int, relations [][]int) int {
	// 1. 建图：graph[prev] 存所有「学完 prev 后才能学」的课程；
	//    indeg[next] 表示 next 还有多少门先修课没学完。
	//    课程编号从 1 开始，所以数组长度是 n+1，下标 0 空着不用。
	graph := make([][]int, n+1)
	indeg := make([]int, n+1)
	for _, r := range relations {
		prev, next := r[0], r[1]
		graph[prev] = append(graph[prev], next)
		indeg[next]++
	}

	// 2. 没有先修课的课程，第一学期就可以学，全部入队。
	queue := make([]int, 0, n)
	for course := 1; course <= n; course++ {
		if indeg[course] == 0 {
			queue = append(queue, course)
		}
	}

	// head 是队首指针：用切片模拟队列，出队只移动 head，避免搬移元素。
	head := 0
	semesters := 0 // 已度过的学期数，也就是 BFS 已剥离的层数
	learned := 0   // 已经学完的课程总数，用于检测环

	// 3. BFS 按层推进：每循环一次，处理一个学期的所有课程。
	for head < len(queue) {
		// 本学期要学的课程数 = 队列中还没处理的元素个数。
		// 先固定这个数量，保证本次只处理当前这一层；
		// 本层新入队的课程属于下一学期，留到下次循环再处理。
		levelSize := len(queue) - head
		for i := 0; i < levelSize; i++ {
			course := queue[head]
			head++
			learned++

			// 学完 course 后，它的每个后继课程都少一门未完成的先修课。
			for _, next := range graph[course] {
				indeg[next]--
				// 入度归零：所有先修课都学完了，下一学期可以学它。
				if indeg[next] == 0 {
					queue = append(queue, next)
				}
			}
		}
		// 这一学期的课全部学完，进入下一学期。
		semesters++
	}

	// 4. 还有课程没被学到：它们之间存在环，互相等待，永远无法学完。
	if learned < n {
		return -1
	}
	return semesters
}
