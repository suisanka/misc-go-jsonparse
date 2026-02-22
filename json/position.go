package json

import "fmt"

type Position struct {
	Index uint
	Line  uint
	Col   uint
}

type Range struct {
	Start Position
	End   Position
}

func MakePosition(index, line, col uint) Position {
	return Position{index, line, col}
}

func (p Position) String() string {
	return fmt.Sprintf("line %d, col %d", p.Line, p.Col)
}
