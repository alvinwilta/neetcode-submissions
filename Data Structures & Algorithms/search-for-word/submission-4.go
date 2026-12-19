func exist(board [][]byte, word string) bool {
	b := NewBoard(board, word)
	return b.WordSearch()
}

type Board struct {
	board [][]byte
	visited [][]bool
	maxRow int
	maxCol int
	word string
}

func NewBoard(board [][]byte, word string) Board {
	visited := make([][]bool, len(board))
	for i, _ := range visited {
		visited[i] = make([]bool,len(board[i]))
	}
	return Board{
		board: board,
		visited: visited,
		maxRow: len(board)-1,
		maxCol: len(board[0])-1,
		word: word,
	}
}

// ValidKey returns (bound check, visit check)
func (b *Board) ValidKey(row, col int) (bool, bool) {
	if row < 0 || row > b.maxRow || col < 0 || col > b.maxCol {
		return false, false
	}
	return true, b.visited[row][col]
}

func (b *Board) WordSearch() bool {
	// check all starting points
	for row, _ := range b.board {
		for col, _ := range b.board[row] {
			if b.Check(row,col,b.word) {
				return true
			}
		}
	}

	return false
}

func (b *Board) Check(row,col int, word string) bool {
	// check self
	if b.board[row][col] != word[0] {
		return false
	}
	b.visited[row][col] = true
	word = string(word[1:])

	if word == "" {
		return true
	}

	var isFound bool
	isValid, isVisited := b.ValidKey(row,col+1)
	if isValid && !isVisited {
		isFound = b.Check(row,col+1, word)
	}

	isValid, isVisited = b.ValidKey(row-1,col)
	if isValid && !isVisited && !isFound {
		isFound = b.Check(row-1,col, word)
	}

	isValid, isVisited = b.ValidKey(row,col-1)
	if isValid && !isVisited && !isFound {
		isFound = b.Check(row,col-1, word)
	}

	isValid, isVisited = b.ValidKey(row+1,col)
	if isValid && !isVisited && !isFound {
		isFound = b.Check(row+1,col, word)
	}

	if !isFound {
		// backtrack
		b.visited[row][col] = false
	}

	return isFound
}