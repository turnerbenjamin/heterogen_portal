package routebuilder

import (
	"fmt"
	"strings"

	mdl "github.com/turnerbenjamin/querystack/querymodel"
)

// tokenType identifies the kinds of tokens recognised by the tokeniser.
type tokenType uint64

const (
	// TokenEmpty is an invalid  or uninitialised token type.
	TokenEmpty tokenType = iota

	// TokenEOF represents the end of the input.
	TokenEOF

	// TokenLogicalOperator represents a recognised logical operator.
	TokenLogicalOperator

	// TokenIdentifier represents an identifier that does not match a more
	// specific token type.
	TokenIdentifier

	// TokenParenL represents an opening parenthesis.
	TokenParenL

	// TokenParenR represents a closing parenthesis.
	TokenParenR

	// TokenComma represents a comma.
	TokenComma
)

// singleCharTokenMap maps characters that terminate identifiers to their
// corresponding token types.
var singleCharTokenMap = map[byte]tokenType{
	'(': TokenParenL,
	')': TokenParenR,
	',': TokenComma,
}

// token represents a single token produced by the tokeniser.
type token struct {
	endIdx int
	Type   tokenType
	Value  string
}

// Tokeniser tokenises query string input and provides sequential and lookahead
// access to the resulting tokens.
type Tokeniser struct {
	input   string
	idx     int
	buffIdx int
	buffer  []token
}

// NewTokeniser creates a Tokeniser for the supplied query string.
func NewTokeniser(input string) *Tokeniser {
	return &Tokeniser{
		input:   input,
		buffer:  make([]token, 0, 64),
		buffIdx: -1,
	}
}

// newTkn creates a token using the tokeniser's current input position as the
// token's end position.
func (t *Tokeniser) newTkn(tType tokenType, v string) token {
	return token{
		endIdx: t.idx,
		Type:   tType,
		Value:  v,
	}
}

// Peek returns the next token without advancing the tokeniser.
func (t *Tokeniser) Peek() token {
	return t.PeekN(1)
}

// PeekN returns the nth upcoming token without advancing the tokeniser.
func (t *Tokeniser) PeekN(n int) token {
	o := t.newTkn(TokenEmpty, "")
	savedBuffIdx := t.buffIdx
	for range n {
		o = t.Next()
	}
	t.buffIdx = savedBuffIdx
	return o
}

// next returns the next token, optionally skipping whitespace tokens.
func (t *Tokeniser) Next() token {
	if (t.buffIdx + 1) < len(t.buffer) {
		t.buffIdx++
		return t.buffer[t.buffIdx]
	}

	// skip whitespace
	if t.idx < len(t.input) && isWhiteSpace(t.input[t.idx]) {
		for t.idx < len(t.input) && isWhiteSpace(t.input[t.idx]) {
			t.idx++
		}
	}

	if t.idx >= len(t.input) {
		t.idx++

		t.buffer = append(t.buffer, t.newTkn(TokenEOF, ""))
		t.buffIdx++

		return t.buffer[t.buffIdx]
	}

	var next token
	b := t.input[t.idx]
	if tt, exists := singleCharTokenMap[b]; exists {
		t.idx++
		next = t.newTkn(tt, string(b))
	} else {
		next = t.readIdentifier()
	}

	t.buffer = append(t.buffer, next)
	t.buffIdx++
	return t.buffer[t.buffIdx]
}

// readIdentifier reads a sequence of characters that forms an identifier,
// stopping at whitespace, recognised single-character tokens, or quotation
// marks.
//
// The resulting identifier is classified into a more specific token type when
// it matches a supported operator or literal.
func (t *Tokeniser) readIdentifier() token {
	start := t.idx

	for t.idx < len(t.input) {
		b := t.input[t.idx]

		if isWhiteSpace(b) {
			break
		}

		if _, exists := singleCharTokenMap[b]; exists {
			break
		}

		if b == '\'' || b == '"' {
			break
		}

		t.idx++
	}

	value := t.input[start:t.idx]
	tokenType, formattedValue := classifyIdentifier(value)

	return t.newTkn(tokenType, formattedValue)
}

func classifyIdentifier(identifier string) (tokenType, string) {
	lIdentifier := strings.ToLower(identifier)

	if _, isLogicalOperation := mdl.SupportedLogicalOperators[lIdentifier]; isLogicalOperation {
		return TokenLogicalOperator, lIdentifier
	}

	return TokenIdentifier, identifier
}

// isWhiteSpace reports whether b is a whitespace character recognised by the
// query tokeniser.
func isWhiteSpace(b byte) bool {
	switch b {
	case '\t', '\n', '\v', '\f', '\r', ' ':
		return true
	default:
		return false
	}
}

// TknErr creates a syntax error associated with a token.
//
// For ordinary tokens, the error includes a short substring of the input ending
// at the offending token to provide additional context. Empty and EOF tokens do
// not have a meaningful input position, so no context is added.
func (t Tokeniser) TknErr(tkn token, m string, a ...any) error {
	if tkn.Type == TokenEmpty || tkn.Type == TokenEOF {
		return fmt.Errorf(m, a...)
	}

	em := fmt.Sprintf(m, a...)

	maxCtxLen := 50
	ctx := t.input[max(0, tkn.endIdx-maxCtxLen):min(len(t.input), tkn.endIdx)]

	return fmt.Errorf("%s: __%s <--", em, ctx)
}
