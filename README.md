# icsjson

Convert an iCalendar (`.ics`) file into JSON.

`icsjson` parses an [RFC 5545](https://www.rfc-editor.org/rfc/rfc5545)
iCalendar document into a component tree and prints it as indented JSON,
preserving the property and parameter order from the source file.

## Install

```sh
go install icsjson/cmd/icsjson@latest
```

Or build from the repository root:

```sh
go build ./cmd/icsjson
```

## Usage

```sh
icsjson <file.ics>
```

For example:

```sh
icsjson holidays-bangalore-2027.ics
```

The JSON is written to standard output; errors go to standard error.

## Output

Each component becomes an object with its name, properties, and nested
components:

```json
{
  "component": "VCALENDAR",
  "properties": [
    { "name": "VERSION", "value": "2.0" },
    {
      "name": "DTSTART",
      "params": [ { "name": "VALUE", "values": ["DATE"] } ],
      "value": "20270101"
    }
  ],
  "components": [ { "component": "VEVENT", "properties": [] } ]
}
```

## Library

The `icsjson` package can be used directly:

```go
cal, err := icsjson.Parse(string(data))
if err != nil {
    // handle error
}
fmt.Print(icsjson.FormatJSON(cal))
```

## Tests

```sh
go test ./...
```
