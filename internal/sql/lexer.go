package sql

import (
	"strings"
	"unicode"
)

type TokenKind int

const (
	TokenKeyword TokenKind = iota
	TokenIdentifier
	TokenNumber
	TokenString
	TokenOperator
	TokenEOF
	TokenError
)

type Token struct {
	Kind  TokenKind
	Value string
}

type Lexer struct {
	input string
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Kind: TokenEOF}
	}

	ch := l.input[l.pos]

	if unicode.IsLetter(rune(ch)) {
		return l.readIdentifier()
	}

	if unicode.IsDigit(rune(ch)) {
		return l.readNumber()
	}

	if ch == '\'' {
		return l.readString()
	}

	if strings.ContainsRune("=,()<>*", rune(ch)) {
		l.pos++
		return Token{Kind: TokenOperator, Value: string(ch)}
	}

	return Token{Kind: TokenError, Value: string(ch)}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		l.pos++
	}
}

func (l *Lexer) readIdentifier() Token {
	start := l.pos
	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) || unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '_' || l.input[l.pos] == '.') {
		l.pos++
	}
	val := l.input[start:l.pos]
	upper := strings.ToUpper(val)
	keywords := map[string]bool{
		"SELECT": true, "INSERT": true, "INTO": true, "VALUES": true,
		"FROM": true, "WHERE": true, "CREATE": true, "TABLE": true,
		"INT": true, "TEXT": true, "PRIMARY": true, "KEY": true,
		"JOIN": true, "ON": true,
	}
	if keywords[upper] {
		return Token{Kind: TokenKeyword, Value: upper}
	}
	return Token{Kind: TokenIdentifier, Value: val}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
		l.pos++
	}
	return Token{Kind: TokenNumber, Value: l.input[start:l.pos]}
}

func (l *Lexer) readString() Token {
	l.pos++ // skip '
	start := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != '\'' {
		l.pos++
	}
	val := l.input[start:l.pos]
	l.pos++ // skip '
	return Token{Kind: TokenString, Value: val}
}
