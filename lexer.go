package icsjson

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// This lexer follows Rob Pike's "Lexical Scanning in Go" design: the scanner
// is a state machine where each state is a function that returns the next
// state. A goroutine drives the machine and emits tokens over a channel, so
// the parser can pull tokens lazily without the lexer and parser sharing any
// mutable position state.

const eof = -1

// stateFn represents the state of the scanner as a function that returns the
// next state.
type stateFn func(*lexer) stateFn

// lexer holds the state of the scanner.
type lexer struct {
	input string    // the string being scanned (already unfolded)
	start int       // start position of the current token
	pos   int       // current position in the input
	width int       // width of the last rune read, for backup()
	items chan item // channel of scanned tokens
}

// lex launches a new scanner for the input string. The caller drains tokens
// via nextItem until it receives itemEOF or itemError.
func lex(input string) *lexer {
	l := &lexer{
		input: input,
		items: make(chan item),
	}
	go l.run()
	return l
}

// run drives the state machine to completion.
func (l *lexer) run() {
	for state := lexName; state != nil; {
		state = state(l)
	}
	close(l.items)
}

// nextItem returns the next token from the input.
func (l *lexer) nextItem() item {
	return <-l.items
}

// next returns the next rune in the input.
func (l *lexer) next() rune {
	if l.pos >= len(l.input) {
		l.width = 0
		return eof
	}
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.width = w
	l.pos += w
	return r
}

// backup steps back one rune. Can be called only once per call of next.
func (l *lexer) backup() {
	l.pos -= l.width
}

// peek returns but does not consume the next rune.
func (l *lexer) peek() rune {
	r := l.next()
	l.backup()
	return r
}

// ignore skips over the pending input before the current position.
func (l *lexer) ignore() {
	l.start = l.pos
}

// emit passes the current token back to the client.
func (l *lexer) emit(t itemType) {
	l.items <- item{t, l.input[l.start:l.pos]}
	l.start = l.pos
}

// errorf emits an error token and terminates the scan.
func (l *lexer) errorf(format string, args ...any) stateFn {
	l.items <- item{itemError, fmt.Sprintf(format, args...)}
	return nil
}

// --- state functions ---

// lexName scans the property/component name at the start of a content line.
// It first skips any blank lines, then reads up to ';' (parameters follow) or
// ':' (the value follows).
func lexName(l *lexer) stateFn {
	// Skip blank lines and leftover newlines between content lines.
	for {
		r := l.next()
		switch r {
		case eof:
			l.emit(itemEOF)
			return nil
		case '\n':
			l.ignore()
			continue
		}
		l.backup()
		break
	}

	for {
		switch r := l.next(); r {
		case eof:
			return l.errorf("unexpected EOF while reading name %q", l.input[l.start:l.pos])
		case ';':
			l.backup()
			l.emit(itemName)
			l.next() // consume ';'
			l.ignore()
			return lexParamName
		case ':':
			l.backup()
			l.emit(itemName)
			l.next() // consume ':'
			l.ignore()
			return lexValue
		case '\n':
			return l.errorf("unexpected end of line while reading name %q", l.input[l.start:l.pos])
		}
	}
}

// lexParamName scans a parameter name, which runs up to the '=' separator.
func lexParamName(l *lexer) stateFn {
	for {
		switch r := l.next(); r {
		case eof:
			return l.errorf("unexpected EOF while reading parameter name")
		case '=':
			l.backup()
			l.emit(itemParamName)
			l.next() // consume '='
			l.ignore()
			return lexParamValue
		case '\n', ':', ';':
			return l.errorf("malformed parameter: missing '='")
		}
	}
}

// lexParamValue scans one parameter value (quoted or bare) and then dispatches
// on the following delimiter: ',' for another value, ';' for another
// parameter, ':' for the property value.
func lexParamValue(l *lexer) stateFn {
	if l.peek() == '"' {
		l.next() // opening quote
		l.ignore()
		for {
			switch r := l.next(); r {
			case eof, '\n':
				return l.errorf("unterminated quoted parameter value")
			case '"':
				l.backup()
				l.emit(itemParamValue)
				l.next() // closing quote
				l.ignore()
				goto delim
			}
		}
	} else {
		for {
			switch r := l.next(); r {
			case eof:
				return l.errorf("unexpected EOF while reading parameter value")
			case ',', ';', ':':
				l.backup()
				l.emit(itemParamValue)
				goto delim
			case '\n':
				return l.errorf("unexpected end of line while reading parameter value")
			}
		}
	}

delim:
	switch r := l.next(); r {
	case ',':
		l.ignore()
		return lexParamValue
	case ';':
		l.ignore()
		return lexParamName
	case ':':
		l.ignore()
		return lexValue
	default:
		return l.errorf("unexpected character %q after parameter value", r)
	}
}

// lexValue scans a property value: everything up to the end of the (unfolded)
// line. The value may be empty.
func lexValue(l *lexer) stateFn {
	for {
		switch r := l.next(); r {
		case eof:
			l.emit(itemValue)
			l.emit(itemEOF)
			return nil
		case '\n':
			l.backup()
			l.emit(itemValue)
			l.next() // consume '\n'
			l.ignore()
			return lexName
		}
	}
}

// unfold reverses RFC 5545 line folding and normalises line endings. A folded
// line is a CRLF (or LF) followed by a single space or tab, which is a
// continuation of the previous line.
func unfold(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\t') {
			i++ // drop the newline and the single folding whitespace byte
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
