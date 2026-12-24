package icsjson

import (
	"fmt"
	"strings"
)

// Param is a single content-line parameter, e.g. VALUE=DATE. A parameter may
// carry more than one value (VALUE=a,b), hence Values is a slice.
type Param struct {
	Name   string
	Values []string
}

// Property is one content line that is not a BEGIN/END, e.g.
// DTSTART;VALUE=DATE:20270101.
type Property struct {
	Name   string
	Params []Param
	Value  string
}

// Component is a BEGIN/END block (VCALENDAR, VEVENT, ...). Components nest, so
// a component holds both its own properties and any child components.
type Component struct {
	Name       string
	Properties []Property
	Children   []*Component
}

// Parse lexes and parses an iCalendar document into a component tree rooted at
// the top-level component (normally VCALENDAR).
func Parse(input string) (*Component, error) {
	l := lex(unfold(input))

	var root *Component
	var stack []*Component // open components, innermost last

	for {
		it := l.nextItem()
		switch it.typ {
		case itemEOF:
			if len(stack) != 0 {
				return nil, fmt.Errorf("ics: unclosed component %s", stack[len(stack)-1].Name)
			}
			if root == nil {
				return nil, fmt.Errorf("ics: empty document, no component found")
			}
			return root, nil

		case itemError:
			return nil, fmt.Errorf("ics: %s", it.val)

		case itemName:
			prop, err := readProperty(l, it.val)
			if err != nil {
				return nil, err
			}

			switch strings.ToUpper(prop.Name) {
			case "BEGIN":
				child := &Component{Name: prop.Value}
				if len(stack) > 0 {
					top := stack[len(stack)-1]
					top.Children = append(top.Children, child)
				} else if root == nil {
					root = child
				} else {
					return nil, fmt.Errorf("ics: second top-level component %s", prop.Value)
				}
				stack = append(stack, child)

			case "END":
				if len(stack) == 0 {
					return nil, fmt.Errorf("ics: END:%s without matching BEGIN", prop.Value)
				}
				top := stack[len(stack)-1]
				if !strings.EqualFold(top.Name, prop.Value) {
					return nil, fmt.Errorf("ics: END:%s does not match BEGIN:%s", prop.Value, top.Name)
				}
				stack = stack[:len(stack)-1]

			default:
				if len(stack) == 0 {
					return nil, fmt.Errorf("ics: property %s outside any component", prop.Name)
				}
				top := stack[len(stack)-1]
				top.Properties = append(top.Properties, *prop)
			}

		default:
			return nil, fmt.Errorf("ics: unexpected token %s", it)
		}
	}
}

// readProperty consumes the parameter and value tokens that follow a name
// token and assembles them into a Property.
func readProperty(l *lexer, name string) (*Property, error) {
	p := &Property{Name: name}
	cur := -1 // index of the parameter currently receiving values

	for {
		it := l.nextItem()
		switch it.typ {
		case itemParamName:
			p.Params = append(p.Params, Param{Name: it.val})
			cur = len(p.Params) - 1
		case itemParamValue:
			if cur < 0 {
				return nil, fmt.Errorf("ics: parameter value %q without a name", it.val)
			}
			p.Params[cur].Values = append(p.Params[cur].Values, it.val)
		case itemValue:
			p.Value = unescapeText(it.val)
			return p, nil
		case itemError:
			return nil, fmt.Errorf("ics: %s", it.val)
		case itemEOF:
			return nil, fmt.Errorf("ics: unexpected EOF while reading property %s", name)
		default:
			return nil, fmt.Errorf("ics: unexpected token %s in property %s", it, name)
		}
	}
}

// unescapeText reverses RFC 5545 TEXT escaping: \\ \; \, and \n/\N. Values
// without a backslash are returned unchanged (the common case).
func unescapeText(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n', 'N':
				b.WriteByte('\n')
			case '\\':
				b.WriteByte('\\')
			case ';':
				b.WriteByte(';')
			case ',':
				b.WriteByte(',')
			default:
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
