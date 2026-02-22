package json

import (
	"errors"
	"fmt"
)

type Parser struct {
	tokenizer *Tokenizer
	cur       Token
}

func MakeParser(tokenizer *Tokenizer) *Parser {
	return &Parser{
		tokenizer: tokenizer,
	}
}

func (p *Parser) Parse() (JSONValue, error) {
	if err := p.advance(); err != nil {
		return nil, err
	}

	val, err := p.parseValue()
	if err != nil {
		return nil, err
	}

	if p.cur != nil {
		return nil, errors.New("parser: unexpected trailing data")
	}

	return val, nil
}

func (p *Parser) advance() error {
	tok, err := p.tokenizer.Next()
	if err != nil {
		return err
	}
	p.cur = tok
	return nil
}

func (p *Parser) parseValue() (JSONValue, error) {
	if p.cur == nil {
		return nil, errors.New("parser: unexpected EOF")
	}

	switch t := p.cur.(type) {
	case *TokenString:
		val := JSONString(t.Value)
		p.advance()
		return &val, nil
	case *TokenNumber:
		val := JSONNumber(t.Value)
		p.advance()
		return &val, nil
	case *TokenBoolean:
		val := JSONBoolean(t.Value)
		p.advance()
		return &val, nil
	case *TokenNull:
		val := JSONNull{}
		p.advance()
		return &val, nil
	case TokenSymbol:
		if t.Value == LBrace {
			return p.parseObject()
		}
		if t.Value == LBracket {
			return p.parseArray()
		}
		return nil, fmt.Errorf("parser: unexpected token: %v", t)
	default:
		return nil, fmt.Errorf("parser: unexpected token type: %T", t)
	}
}

func (p *Parser) parseObject() (JSONValue, error) {
	p.advance() // consume '{'

	obj := make(JSONObject)

	if sym, ok := p.cur.(TokenSymbol); ok && sym.Value == RBrace {
		p.advance()
		return &obj, nil
	}

	for {
		keyToken, ok := p.cur.(*TokenString)
		if !ok {
			return nil, fmt.Errorf("parser: expected string key, got %v", p.cur)
		}
		key := keyToken.Value
		p.advance()

		if sym, ok := p.cur.(TokenSymbol); !ok || sym.Value != Colon {
			return nil, fmt.Errorf("expected ':', got %v", p.cur)
		}
		p.advance()

		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		obj[key] = val

		if sym, ok := p.cur.(TokenSymbol); ok {
			if sym.Value == RBrace {
				p.advance()
				return &obj, nil
			}
			if sym.Value == Comma {
				p.advance()
				continue
			}
		}

		return nil, fmt.Errorf("parser: expected ',' or '}', got %v", p.cur)
	}
}

func (p *Parser) parseArray() (JSONValue, error) {
	p.advance() // consume '['

	arr := make(JSONArray, 0)

	if sym, ok := p.cur.(TokenSymbol); ok && sym.Value == RBracket {
		p.advance()
		return &arr, nil
	}

	for {
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		arr = append(arr, val)

		if sym, ok := p.cur.(TokenSymbol); ok {
			if sym.Value == RBracket {
				p.advance()
				return &arr, nil
			}
			if sym.Value == Comma {
				p.advance()
				continue
			}
		}

		return nil, fmt.Errorf("parser: expected ',' or ']', got %v", p.cur)
	}
}
