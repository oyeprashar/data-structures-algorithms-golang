package graph

func orangesRotting(grid [][]int) int {

	/*
		This is a perfect example of multi source BFS
		We need to count the levels while we do this
		The BFS stops when there are no oranges to rot
	*/

	queue := [][2]int{}
	freshCount := 0

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == 2 {
				queue = append(queue, [2]int{i, j})
			} else if grid[i][j] == 1 {
				freshCount++
			}

		}
	}

	if freshCount == 0 {
		return 0
	}

	if len(queue) == 0 {
		return -1
	}

	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	time := 0

	for len(queue) > 0 {

		currLen := len(queue)

		for i := 0; i < currLen; i++ {

			curr := queue[0]
			queue = queue[1:]

			for _, direction := range directions {

				newRow := curr[0] + direction[0]
				newCol := curr[1] + direction[1]

				if newRow < 0 || newRow >= len(grid) {
					continue
				}

				if newCol < 0 || newCol >= len(grid[0]) {
					continue
				}

				if grid[newRow][newCol] == 1 {
					freshCount--
					grid[newRow][newCol] = 2
					queue = append(queue, [2]int{newRow, newCol})
				}

			}

		}

		time++

		if freshCount == 0 {
			return time
		}

	}

	return -1

}
