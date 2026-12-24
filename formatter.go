package icsjson

import (
	"fmt"
	"strings"
)

// FormatJSON renders a parsed component tree as indented JSON. It is a
// hand-written encoder (no encoding/json) so the whole pipeline
// lexer -> parser -> formatter stays self-contained, and so property and
// parameter order from the source file is preserved. The shape is:
//
//	{
//	  "component": "VCALENDAR",
//	  "properties": [
//	    { "name": "VERSION", "value": "2.0" },
//	    { "name": "DTSTART", "params": [ { "name": "VALUE", "values": ["DATE"] } ], "value": "20270101" }
//	  ],
//	  "components": [ { "component": "VEVENT", ... } ]
//	}
func FormatJSON(root *Component) string {
	var w jsonWriter
	componentJSON(root).write(&w)
	w.b.WriteByte('\n')
	return w.b.String()
}

// componentJSON maps a Component onto an ordered JSON value tree.
func componentJSON(c *Component) jsonValue {
	obj := jsonObject{{"component", jsonString(c.Name)}}

	props := make(jsonArray, 0, len(c.Properties))
	for _, p := range c.Properties {
		pm := jsonObject{{"name", jsonString(p.Name)}}
		if len(p.Params) > 0 {
			params := make(jsonArray, 0, len(p.Params))
			for _, pr := range p.Params {
				vals := make(jsonArray, 0, len(pr.Values))
				for _, v := range pr.Values {
					vals = append(vals, jsonString(v))
				}
				params = append(params, jsonObject{
					{"name", jsonString(pr.Name)},
					{"values", vals},
				})
			}
			pm = append(pm, jsonMember{"params", params})
		}
		pm = append(pm, jsonMember{"value", jsonString(p.Value)})
		props = append(props, pm)
	}
	obj = append(obj, jsonMember{"properties", props})

	if len(c.Children) > 0 {
		children := make(jsonArray, 0, len(c.Children))
		for _, ch := range c.Children {
			children = append(children, componentJSON(ch))
		}
		obj = append(obj, jsonMember{"components", children})
	}
	return obj
}

// --- a tiny ordered JSON model with a pretty-printing writer ---

type jsonWriter struct {
	b      strings.Builder
	indent int
}

func (w *jsonWriter) pad() {
	for i := 0; i < w.indent; i++ {
		w.b.WriteString("  ")
	}
}

// quote writes s as a JSON string literal with the required escaping.
func (w *jsonWriter) quote(s string) {
	w.b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			w.b.WriteString(`\"`)
		case '\\':
			w.b.WriteString(`\\`)
		case '\n':
			w.b.WriteString(`\n`)
		case '\r':
			w.b.WriteString(`\r`)
		case '\t':
			w.b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&w.b, `\u%04x`, r)
			} else {
				w.b.WriteRune(r)
			}
		}
	}
	w.b.WriteByte('"')
}

type jsonValue interface {
	write(w *jsonWriter)
}

type jsonString string

func (s jsonString) write(w *jsonWriter) { w.quote(string(s)) }

type jsonArray []jsonValue

func (a jsonArray) write(w *jsonWriter) {
	if len(a) == 0 {
		w.b.WriteString("[]")
		return
	}
	w.b.WriteString("[\n")
	w.indent++
	for i, v := range a {
		w.pad()
		v.write(w)
		if i < len(a)-1 {
			w.b.WriteByte(',')
		}
		w.b.WriteByte('\n')
	}
	w.indent--
	w.pad()
	w.b.WriteByte(']')
}

type jsonMember struct {
	key string
	val jsonValue
}

type jsonObject []jsonMember

func (o jsonObject) write(w *jsonWriter) {
	if len(o) == 0 {
		w.b.WriteString("{}")
		return
	}
	w.b.WriteString("{\n")
	w.indent++
	for i, m := range o {
		w.pad()
		w.quote(m.key)
		w.b.WriteString(": ")
		m.val.write(w)
		if i < len(o)-1 {
			w.b.WriteByte(',')
		}
		w.b.WriteByte('\n')
	}
	w.indent--
	w.pad()
	w.b.WriteByte('}')
}
