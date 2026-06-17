package parser

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const clfTimeLayout = "02/Jan/2006:15:04:05 -0700"

// Parse parses one Apache Common Log Format line into an Entry.
func Parse(line string) (Entry, error) {
	var entry Entry

	rest := strings.TrimSpace(line)
	var ok bool
	if entry.RemoteHost, rest, ok = takeToken(rest); !ok {
		return entry, fmt.Errorf("parse remote host: missing field")
	}
	if entry.Ident, rest, ok = takeToken(rest); !ok {
		return entry, fmt.Errorf("parse ident: missing field")
	}
	entry.Ident = emptyDash(entry.Ident)
	if entry.AuthUser, rest, ok = takeToken(rest); !ok {
		return entry, fmt.Errorf("parse auth user: missing field")
	}
	entry.AuthUser = emptyDash(entry.AuthUser)

	timeText, rest, err := takeBracketed(rest)
	if err != nil {
		return entry, err
	}
	entry.Time, err = time.Parse(clfTimeLayout, timeText)
	if err != nil {
		return entry, fmt.Errorf("parse time: %w", err)
	}

	requestText, rest, err := takeQuoted(rest)
	if err != nil {
		return entry, err
	}
	if err := parseRequest(requestText, &entry); err != nil {
		return entry, err
	}

	statusText, rest, ok := takeToken(rest)
	if !ok {
		return entry, fmt.Errorf("parse status: missing field")
	}
	entry.Status, err = parseStatus(statusText)
	if err != nil {
		return entry, err
	}

	bytesText, rest, ok := takeToken(rest)
	if !ok {
		return entry, fmt.Errorf("parse bytes: missing field")
	}
	if bytesText == "-" {
		entry.Bytes = 0
		entry.HasBody = false
	} else {
		entry.Bytes, err = parseBytes(bytesText)
		if err != nil {
			return entry, err
		}
		entry.HasBody = true
	}

	if strings.TrimSpace(rest) != "" {
		return entry, fmt.Errorf("parse trailing fields: %q", strings.TrimSpace(rest))
	}

	return entry, nil
}

func emptyDash(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

func parseStatus(s string) (int, error) {
	if len(s) != 3 || !allDigits(s) {
		return 0, fmt.Errorf("parse status: expected three digits, got %q", s)
	}
	status, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse status: %w", err)
	}
	return status, nil
}

func parseBytes(s string) (int64, error) {
	if s == "" || !allDigits(s) {
		return 0, fmt.Errorf("parse bytes: expected digits or '-', got %q", s)
	}
	bytes, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse bytes: %w", err)
	}
	return bytes, nil
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func takeToken(s string) (string, string, bool) {
	s = strings.TrimLeft(s, " \t")
	if s == "" {
		return "", "", false
	}
	idx := strings.IndexAny(s, " \t")
	if idx < 0 {
		return s, "", true
	}
	return s[:idx], s[idx+1:], true
}

func takeBracketed(s string) (string, string, error) {
	s = strings.TrimLeft(s, " \t")
	if !strings.HasPrefix(s, "[") {
		return "", "", fmt.Errorf("parse time: missing opening bracket")
	}
	end := strings.IndexByte(s, ']')
	if end < 0 {
		return "", "", fmt.Errorf("parse time: missing closing bracket")
	}
	return s[1:end], s[end+1:], nil
}

func takeQuoted(s string) (string, string, error) {
	s = strings.TrimLeft(s, " \t")
	if !strings.HasPrefix(s, "\"") {
		return "", "", fmt.Errorf("parse request: missing opening quote")
	}
	end := strings.IndexByte(s[1:], '"')
	if end < 0 {
		return "", "", fmt.Errorf("parse request: missing closing quote")
	}
	end++
	return s[1:end], s[end+1:], nil
}

func parseRequest(request string, entry *Entry) error {
	parts := strings.Fields(request)
	if len(parts) != 3 {
		return fmt.Errorf("parse request: expected method path proto, got %d fields", len(parts))
	}
	entry.Method = parts[0]
	entry.Path = parts[1]
	entry.Proto = parts[2]
	return nil
}
