package json

import "fmt"

const (
	LBrace = '{'
	RBrace = '}'
	LBracket = '['
	RBracket = ']'
	Colon = ':'
	Comma = ','
)

type Token interface{}

type TokenBoolean struct {
	Value bool
}

func (b TokenBoolean) String() string {
	return fmt.Sprintf("Boolean(%v)", b.Value)
}

type TokenNull struct{}

func (n TokenNull) String() string {
	return "Null"
}

type TokenSymbol struct {
	Value rune
}

func (s TokenSymbol) String() string {
	return fmt.Sprintf("Symbol(%c)", s.Value)
}

type TokenString struct {
	Value string
}

func (s TokenString) String() string {
	return fmt.Sprintf("String(%s)", s.Value)
}

type TokenNumber struct {
	Value float64
}

func (n TokenNumber) String() string {
	return fmt.Sprintf("Number(%f)", n.Value)
}
