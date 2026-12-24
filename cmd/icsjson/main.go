// Command icsjson reads an iCalendar (.ics) file and prints it as JSON.
//
//	icsjson holidays-bangalore-2027.ics
package main

import (
	"fmt"
	"os"

	"github.com/rajiv-k/icsjson"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file.ics>\n", os.Args[0])
		os.Exit(2)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "icsjson:", err)
		os.Exit(1)
	}

	cal, err := icsjson.Parse(string(data))
	if err != nil {
		fmt.Fprintln(os.Stderr, "icsjson:", err)
		os.Exit(1)
	}

	fmt.Print(icsjson.FormatJSON(cal))
}
