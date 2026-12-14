package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestTimeline(t *testing.T) {
	line := "{\"type\":\"response_item\",\"payload\":{\"type\":\"function_call\",\"name\":\"read\",\"arguments\":\"file\"}}\n"
	s, e := load(strings.NewReader(line+line+"bad\n"), 0)
	if e != nil || s.Duplicates != 1 || s.Skipped != 1 {
		t.Fatal(s, e)
	}
	short, _ := load(strings.NewReader(line+line), 1)
	if len(short.Rows) != 1 {
		t.Fatal(short)
	}
}
func TestBlocks(t *testing.T) {
	x, e := decode([]byte("{\"type\":\"assistant\",\"message\":{\"content\":[{\"type\":\"text\",\"text\":\"hi\"},{\"type\":\"tool_use\",\"name\":\"Edit\",\"input\":{\"file_path\":\"x\"}}]}}"))
	if e != nil || len(x) != 2 || x[1].Path != "x" {
		t.Fatal(x, e)
	}
}
func TestEscape(t *testing.T) {
	var b bytes.Buffer
	err := template.Must(template.New("x").Parse(page)).Execute(&b, []Session{{Rows: []Event{{Text: "<script>attack"}}}})
	if err != nil || strings.Contains(b.String(), "<script>attack") {
		t.Fatal(err)
	}
}
