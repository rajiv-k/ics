package icsjson

import (
	"encoding/json"
	"os"
	"testing"
)

// collect drains the lexer and returns all tokens, including the terminating
// itemEOF or itemError.
func collect(input string) []item {
	l := lex(unfold(input))
	var out []item
	for {
		it := l.nextItem()
		out = append(out, it)
		if it.typ == itemEOF || it.typ == itemError {
			return out
		}
	}
}

func TestUnfold(t *testing.T) {
	// The space after the CRLF is the fold indicator and is removed along with
	// the line break (RFC 5545 3.1), so the two halves join directly.
	in := "SUMMARY:a very lo\r\n ng line\r\nUID:x\r\n"
	got := unfold(in)
	want := "SUMMARY:a very long line\nUID:x\n"
	if got != want {
		t.Fatalf("unfold:\n got %q\nwant %q", got, want)
	}
}

func TestLexContentLine(t *testing.T) {
	got := collect("DTSTART;VALUE=DATE:20270101\n")
	want := []item{
		{itemName, "DTSTART"},
		{itemParamName, "VALUE"},
		{itemParamValue, "DATE"},
		{itemValue, "20270101"},
		{itemEOF, ""},
	}
	if len(got) != len(want) {
		t.Fatalf("token count: got %d want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d: got %s want %s", i, got[i], want[i])
		}
	}
}

func TestLexMultiValueParam(t *testing.T) {
	got := collect(`ATTENDEE;MEMBER="a","b":mailto:x` + "\n")
	want := []item{
		{itemName, "ATTENDEE"},
		{itemParamName, "MEMBER"},
		{itemParamValue, "a"},
		{itemParamValue, "b"},
		{itemValue, "mailto:x"},
		{itemEOF, ""},
	}
	if len(got) != len(want) {
		t.Fatalf("token count: got %d want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d: got %s want %s", i, got[i], want[i])
		}
	}
}

const sample = "BEGIN:VCALENDAR\nVERSION:2.0\n" +
	"BEGIN:VEVENT\nUID:1\nDTSTART;VALUE=DATE:20270101\nSUMMARY:New Year\nEND:VEVENT\n" +
	"END:VCALENDAR\n"

func TestParseSample(t *testing.T) {
	cal, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if cal.Name != "VCALENDAR" {
		t.Errorf("root name = %q, want VCALENDAR", cal.Name)
	}
	if len(cal.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(cal.Children))
	}
	ev := cal.Children[0]
	if ev.Name != "VEVENT" {
		t.Errorf("child name = %q, want VEVENT", ev.Name)
	}

	var start *Property
	for i := range ev.Properties {
		if ev.Properties[i].Name == "DTSTART" {
			start = &ev.Properties[i]
		}
	}
	if start == nil {
		t.Fatal("DTSTART not found")
	}
	if start.Value != "20270101" {
		t.Errorf("DTSTART value = %q, want 20270101", start.Value)
	}
	if len(start.Params) != 1 || start.Params[0].Name != "VALUE" ||
		len(start.Params[0].Values) != 1 || start.Params[0].Values[0] != "DATE" {
		t.Errorf("DTSTART params = %+v, want VALUE=[DATE]", start.Params)
	}
}

func TestParseMismatchedEnd(t *testing.T) {
	_, err := Parse("BEGIN:VCALENDAR\nEND:VEVENT\n")
	if err == nil {
		t.Fatal("expected error for mismatched END, got nil")
	}
}

func TestUnescapeText(t *testing.T) {
	got := unescapeText(`Lunch\, then \; a nap\nbye`)
	want := "Lunch, then ; a nap\nbye"
	if got != want {
		t.Errorf("unescapeText = %q, want %q", got, want)
	}
}

// TestFormatJSONValid parses the real calendar in this directory, formats it,
// and checks that the output is valid JSON with the expected structure.
func TestFormatJSONValid(t *testing.T) {
	data, err := os.ReadFile("../holidays-bangalore-2027.ics")
	if err != nil {
		t.Skipf("sample .ics not found: %v", err)
	}
	cal, err := Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}

	out := FormatJSON(cal)

	// It must round-trip through the standard JSON decoder.
	var tree struct {
		Component  string `json:"component"`
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
		Components []struct {
			Component string `json:"component"`
		} `json:"components"`
	}
	if err := json.Unmarshal([]byte(out), &tree); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out)
	}
	if tree.Component != "VCALENDAR" {
		t.Errorf("component = %q, want VCALENDAR", tree.Component)
	}
	if len(tree.Components) != 18 {
		t.Errorf("VEVENT count = %d, want 18", len(tree.Components))
	}
}
