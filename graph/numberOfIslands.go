package graph

func dfs(currRow, currCol int, grid [][]byte, visited map[[2]int]struct{}, directions [][2]int) {

	if currRow < 0 || currRow >= len(grid) {
		return
	}

	if currCol < 0 || currCol >= len(grid[0]) {
		return
	}

	if string(grid[currRow][currCol]) == "0" {
		return
	}

	key := [2]int{currRow, currCol}
	_, isVisited := visited[key]
	if isVisited == true {
		return
	}

	visited[key] = struct{}{}

	for _, direction := range directions {
		newRow := currRow + direction[0]
		newCol := currCol + direction[1]
		dfs(newRow, newCol, grid, visited, directions)
	}

}

func numIslands(grid [][]byte) int {

	/*
	   The number of islands == number of connected components in this graph

	*/

	visited := make(map[[2]int]struct{})
	directions := [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	count := 0

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {

			key := [2]int{i, j}
			_, isVisited := visited[key]

			if string(grid[i][j]) == "1" && isVisited == false {
				count++
				dfs(i, j, grid, visited, directions)

			}

		}
	}

	return count

}
