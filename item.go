package icsjson

import "fmt"

// itemType identifies the kind of token the lexer emits.
//
// After line unfolding an iCalendar (RFC 5545) stream is a sequence of
// "content lines":
//
//	name *(";" param-name "=" param-value *("," param-value)) ":" value
//
// The lexer flattens that grammar into this small token vocabulary; the
// structural punctuation (';', '=', ',', ':') is consumed by the state
// functions and never surfaces as a token, which keeps the parser trivial.
type itemType int

const (
	itemError      itemType = iota // an error occurred; val holds the message
	itemEOF                        // end of input
	itemName                       // a property or component name (e.g. BEGIN, DTSTART)
	itemParamName                  // a parameter name (e.g. VALUE)
	itemParamValue                 // a single parameter value (e.g. DATE)
	itemValue                      // the property value, everything after ':'
)

// item is a single token produced by the lexer.
type item struct {
	typ itemType
	val string
}

func (i item) String() string {
	switch i.typ {
	case itemEOF:
		return "EOF"
	case itemError:
		return "error: " + i.val
	}
	name := map[itemType]string{
		itemName:       "name",
		itemParamName:  "param-name",
		itemParamValue: "param-value",
		itemValue:      "value",
	}[i.typ]
	return fmt.Sprintf("%s(%q)", name, i.val)
}
