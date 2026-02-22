package json

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const whitespaces = " \t\n\r"

func MakeTokenizer(input []rune) *Tokenizer {
	return &Tokenizer{
		input: input,
		line:  1,
		col:   1,
	}
}

type Tokenizer struct {
	input []rune
	pos   uint
	line  uint
	col   uint
}

//go:inline
func (t *Tokenizer) position() Position {
	return MakePosition(t.pos, t.line, t.col)
}

//go:inline
func (t *Tokenizer) Done() bool {
	return t.pos >= uint(len(t.input))
}

//go:inline
func (t *Tokenizer) peek() (ch rune, eof bool) {
	if t.Done() {
		return 0, true
	}
	return t.input[t.pos], false
}

func (t *Tokenizer) take() (ch rune, eof bool) {
	ch, eof = t.peek()
	if eof {
		return
	}

	t.pos++
	t.col++
	if ch == '\n' {
		t.line++
		t.col = 0
	}
	return
}

func (t *Tokenizer) trim(chars string) (eof bool) {
	var ch rune
	for {
		ch, eof = t.peek()
		if eof || !strings.ContainsRune(chars, ch) {
			return
		}
		t.take()
	}
}

func (t *Tokenizer) collectUntil(sb *strings.Builder, chars string) (ch rune, eof bool) {
	for {
		ch, eof = t.take()
		if eof || strings.ContainsRune(chars, ch) {
			return
		}
		sb.WriteRune(ch)
	}
}

func (t *Tokenizer) collectN(n uint) (s string, err error) {
	sb := &strings.Builder{}
	for i := uint(0); i < n; i++ {
		ch, eof := t.take()
		if eof {
			err = t.makeError("unexpected EOF")
			return
		}
		sb.WriteRune(ch)
	}
	s = sb.String()
	return
}

func (t *Tokenizer) makeError(msg string) error {
	return errors.New("tokenizer: " + msg + " at " + t.position().String())
}

func (t *Tokenizer) takeString() (token *TokenString, err error) {
	sb := &strings.Builder{}
	for {
		ch, eof := t.collectUntil(sb, "\\\"")
		if ch == '"' {
			token = &TokenString{sb.String()}
			break
		}

		if eof {
			err = t.makeError("unexpected EOF")
			return
		}

		ch, eof = t.take()
		if eof {
			err = t.makeError("unexpected EOF")
			return
		}

		switch ch {
		case '"', '\\', '/':
			sb.WriteRune(ch)
		case 'b':
			sb.WriteRune('\b')
		case 'f':
			sb.WriteRune('\f')
		case 'n':
			sb.WriteRune('\n')
		case 'r':
			sb.WriteRune('\r')
		case 't':
			sb.WriteRune('\t')
		case 'u':
			var hex string
			hex, err = t.collectN(4)
			if err != nil {
				err = t.makeError("invalid unicode escape sequence")
				return
			}

			var n uint64
			n, err = strconv.ParseUint(hex, 16, 32)
			if err != nil {
				err = t.makeError("invalid unicode escape sequence")
				return
			}
			sb.WriteRune(rune(n))
		default:
			err = t.makeError("invalid string escape sequence")
			return
		}
	}

	if err != nil {
		return
	}

	token = &TokenString{sb.String()}
	return
}

func (t *Tokenizer) takeNumber() (token *TokenNumber, err error) {
	sb := &strings.Builder{}

	// optional sign
	ch, eof := t.peek()
	if !eof && ch == '-' {
		sb.WriteRune(ch)
		t.take()
	}

	// integer part
	ch, eof = t.peek()
	if eof {
		err = t.makeError("unexpected EOF in number")
		return
	}

	if ch == '0' {
		sb.WriteRune(ch)
		t.take()
		// If next is digit, error (leading zero)
		ch, eof = t.peek()
		if !eof && ch >= '0' && ch <= '9' {
			err = t.makeError("leading zero not allowed")
			return
		}
	} else if ch >= '1' && ch <= '9' {
		sb.WriteRune(ch)
		t.take()
		for {
			ch, eof = t.peek()
			if !eof && ch >= '0' && ch <= '9' {
				sb.WriteRune(ch)
				t.take()
			} else {
				break
			}
		}
	} else {
		err = t.makeError("invalid number format")
		return
	}

	// fraction part
	ch, eof = t.peek()
	if !eof && ch == '.' {
		sb.WriteRune(ch)
		t.take()
		// must have at least one digit
		ch, eof = t.peek()
		if eof || !(ch >= '0' && ch <= '9') {
			err = t.makeError("invalid fraction format")
			return
		}
		sb.WriteRune(ch)
		t.take()
		for {
			ch, eof = t.peek()
			if !eof && ch >= '0' && ch <= '9' {
				sb.WriteRune(ch)
				t.take()
			} else {
				break
			}
		}
	}

	// exponent part
	ch, eof = t.peek()
	if !eof && (ch == 'e' || ch == 'E') {
		sb.WriteRune(ch)
		t.take()
		// optional sign
		ch, eof = t.peek()
		if !eof && (ch == '+' || ch == '-') {
			sb.WriteRune(ch)
			t.take()
		}
		// must have at least one digit
		ch, eof = t.peek()
		if eof || !(ch >= '0' && ch <= '9') {
			err = t.makeError("invalid exponent format")
			return
		}
		sb.WriteRune(ch)
		t.take()
		for {
			ch, eof = t.peek()
			if !eof && ch >= '0' && ch <= '9' {
				sb.WriteRune(ch)
				t.take()
			} else {
				break
			}
		}
	}

	s := sb.String()
	f, parseErr := strconv.ParseFloat(s, 64)
	if parseErr != nil {
		err = t.makeError("invalid number: " + parseErr.Error())
		return
	}

	token = &TokenNumber{f}
	return
}

func (t *Tokenizer) takeExact(s string) (err error) {
	for _, r := range s {
		ch, eof := t.take()
		if eof {
			err = t.makeError("unexpected EOF")
			return
		}
		if ch != r {
			err = t.makeError(fmt.Sprintf("expected '%c', got '%c'", r, ch))
			return
		}
	}
	return
}

func (t *Tokenizer) takeTrue() (token *TokenBoolean, err error) {
	err = t.takeExact("true")
	if err == nil {
		token = &TokenBoolean{true}
	}
	return
}

func (t *Tokenizer) takeFalse() (token *TokenBoolean, err error) {
	err = t.takeExact("false")
	if err == nil {
		token = &TokenBoolean{false}
	}
	return
}

func (t *Tokenizer) takeNull() (token *TokenNull, err error) {
	err = t.takeExact("null")
	if err == nil {
		token = &TokenNull{}
	}
	return
}

func (t *Tokenizer) Next() (token Token, err error) {
	eof := t.trim(whitespaces)

	ch, eof := t.peek()
	if eof {
		return
	}

	if ch == '-' || (ch >= '0' && ch <= '9') {
		token, err = t.takeNumber()
		return
	}

	if ch == 't' {
		token, err = t.takeTrue()
		return
	}

	if ch == 'f' {
		token, err = t.takeFalse()
		return
	}

	if ch == 'n' {
		token, err = t.takeNull()
		return
	}

	t.take()

	if ch == '"' {
		token, err = t.takeString()
		return
	}

	switch ch {
	case '{':
		token = TokenSymbol{LBrace}
	case '}':
		token = TokenSymbol{RBrace}
	case '[':
		token = TokenSymbol{LBracket}
	case ']':
		token = TokenSymbol{RBracket}
	case ':':
		token = TokenSymbol{Colon}
	case ',':
		token = TokenSymbol{Comma}
	case '"':
		token, err = t.takeString()
	default:
		err = t.makeError("invalid token")
	}

	return
}
