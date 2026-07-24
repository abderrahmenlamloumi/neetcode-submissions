func isValidSudoku(board [][]byte) bool {
    var rows [9][9]bool
    var cols [9][9]bool
    var boxes [9][9]bool

    for r := 0; r < 9; r++ {
        for c := 0; c < 9; c++ {
            // Skip empty cells
            if board[r][c] == '.' {
                continue
            }

            // Convert the byte character to an integer index (0 to 8)
            digit := board[r][c] - '1'
            
            // Calculate which of the 9 sub-boxes we are currently in
            boxIndex := (r/3)*3 + (c / 3)

            // If the digit has already been seen in the current row, column, or box, it's invalid
            if rows[r][digit] || cols[c][digit] || boxes[boxIndex][digit] {
                return false
            }

            // Mark the digit as seen
            rows[r][digit] = true
            cols[c][digit] = true
            boxes[boxIndex][digit] = true
        }
    }

    return true
}