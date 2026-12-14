package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"strings"
	"time"
)

type Event struct {
	Timestamp string  `json:"timestamp"`
	Type      string  `json:"type"`
	Text      string  `json:"text"`
	Tool      string  `json:"tool"`
	Path      string  `json:"path"`
	Tokens    int     `json:"tokens"`
	Cost      float64 `json:"cost_usd"`
}
type Session struct {
	Rows                []Event
	Tokens              int
	Cost                float64
	Duplicates, Skipped int
}

func decode(line []byte) ([]Event, error) {
	var r struct {
		Event
		Payload struct{ Type, Message, Name, Arguments, Output string }
		Message struct {
			Role    string
			Content json.RawMessage
		}
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, err
	}
	e := r.Event
	switch e.Type {
	case "event_msg":
		switch r.Payload.Type {
		case "user_message":
			e.Type = "user"
		case "agent_message":
			e.Type = "assistant"
		default:
			return nil, nil
		}
		e.Text = r.Payload.Message
	case "response_item":
		switch r.Payload.Type {
		case "function_call":
			e.Type = "tool"
			e.Tool = r.Payload.Name
			e.Text = r.Payload.Arguments
		case "function_call_output":
			e.Type = "result"
			e.Text = r.Payload.Output
		default:
			return nil, nil
		}
	case "user", "assistant":
		if r.Message.Content != nil {
			if json.Unmarshal(r.Message.Content, &e.Text) != nil {
				var blocks []struct {
					Type, Text, Name string
					Input, Content   json.RawMessage
				}
				if err := json.Unmarshal(r.Message.Content, &blocks); err != nil {
					return nil, err
				}
				var events []Event
				for _, b := range blocks {
					item := e
					switch b.Type {
					case "text":
						item.Text = b.Text
					case "tool_use":
						item.Type = "tool"
						item.Tool = b.Name
						item.Text = string(b.Input)
						var arg struct {
							File string `json:"file_path"`
						}
						json.Unmarshal(b.Input, &arg)
						item.Path = arg.File
					case "tool_result":
						item.Type = "result"
						item.Text = string(b.Content)
					default:
						continue
					}
					events = append(events, item)
				}
				return events, nil
			}
		}
	case "tool", "result", "edit", "error", "checkpoint":
	default:
		return nil, nil
	}
	return []Event{e}, nil
}
func load(src io.Reader, limit int) (Session, error) {
	var s Session
	seen := map[string]bool{}
	scan := bufio.NewScanner(src)
	scan.Buffer(make([]byte, 65536), 16<<20)
	for scan.Scan() {
		events, err := decode(scan.Bytes())
		if err != nil || len(events) == 0 {
			s.Skipped++
			continue
		}
		for _, e := range events {
			if e.Type == "tool" {
				key := e.Tool + "\x00" + e.Text
				if seen[key] {
					s.Duplicates++
				}
				seen[key] = true
			}
			s.Tokens += e.Tokens
			s.Cost += e.Cost
			s.Rows = append(s.Rows, e)
			if limit > 0 && len(s.Rows) >= limit {
				return s, nil
			}
		}
	}
	return s, scan.Err()
}
func read(path string, n int) (Session, error) {
	f, e := os.Open(path)
	if e != nil {
		return Session{}, e
	}
	defer f.Close()
	return load(f, n)
}
func run() error {
	compare := flag.String("compare", "", "second transcript")
	at := flag.Int("at", 0, "stop at event number")
	branch := flag.String("branch", "", "save prefix to a new JSONL file")
	html := flag.String("html", "", "create an offline HTML timeline")
	play := flag.Duration("play", 0, "delay between terminal events, e.g. 400ms")
	flag.Parse()
	if flag.NArg() != 1 || *at < 0 {
		return errors.New("usage: agentreplay [flags] session.jsonl")
	}
	s, e := read(flag.Arg(0), *at)
	if e != nil {
		return e
	}
	if len(s.Rows) == 0 {
		return errors.New("no supported events")
	}
	sessions := []Session{s}
	if *compare != "" {
		other, err := read(*compare, *at)
		if err != nil {
			return err
		}
		sessions = append(sessions, other)
	}
	if *branch != "" {
		f, err := os.OpenFile(*branch, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		for _, row := range s.Rows {
			if err = enc.Encode(row); err != nil {
				f.Close()
				return err
			}
		}
		if err = f.Close(); err != nil {
			return err
		}
	}
	if *html != "" {
		var buf bytes.Buffer
		if err := template.Must(template.New("timeline").Parse(page)).Execute(&buf, sessions); err != nil {
			return err
		}
		f, err := os.OpenFile(*html, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(buf.Bytes())
		if err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	for i, x := range sessions {
		fmt.Printf("Run %d | %d events | %d repeated calls | %d reported tokens | $%.4f reported | %d skipped records\n", i+1, len(x.Rows), x.Duplicates, x.Tokens, x.Cost, x.Skipped)
		for j, r := range x.Rows {
			fmt.Printf("%03d %-12s %q %q %q\n", j+1, r.Type, r.Tool, r.Path, strings.TrimSpace(r.Text))
			if *play > 0 {
				time.Sleep(*play)
			}
		}
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
