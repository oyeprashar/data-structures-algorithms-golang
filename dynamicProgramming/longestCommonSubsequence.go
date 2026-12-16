package dynamicProgramming

func longestCommonSubsequence(text1 string, text2 string) int {
	memory := [][]int{}

	for i := 0; i < len(text1)+1; i++ {
		currRow := []int{}
		for j := 0; j < len(text2)+1; j++ {
			currRow = append(currRow, 0)
		}
		memory = append(memory, currRow)
	}

	for i := 1; i < len(text1)+1; i++ {
		for j := 1; j < len(text2)+1; j++ {

			if string(text1[i-1]) == string(text2[j-1]) {
				memory[i][j] = 1 + memory[i-1][j-1]
			} else {
				memory[i][j] = max(memory[i-1][j], memory[i][j-1])
			}

		}
	}

	return memory[len(text1)][len(text2)]

}
