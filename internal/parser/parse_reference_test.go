package parser

import (
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var referenceCLF = regexp.MustCompile(`^(\S+) (\S+) (\S+) \[([^\]]+)\] "([^"]*)" ([0-9]{3}) ([0-9]+|-)$`)

func TestParseMatchesRegexReference(t *testing.T) {
	data, err := os.ReadFile("../../testdata/access.log")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}

	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		line := strings.TrimRight(line, "\r")
		t.Run(line, func(t *testing.T) {
			got, err := Parse(line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			want, err := referenceParse(line)
			if err != nil {
				t.Fatalf("referenceParse() error = %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Parse() = %#v, want %#v", got, want)
			}
		})
	}
}

func referenceParse(line string) (Entry, error) {
	var entry Entry
	match := referenceCLF.FindStringSubmatch(strings.TrimSpace(line))
	if match == nil {
		return entry, errReferenceNoMatch
	}

	parsedTime, err := time.Parse(clfTimeLayout, match[4])
	if err != nil {
		return entry, err
	}

	request := strings.Fields(match[5])
	if len(request) != 3 {
		return entry, errReferenceBadRequest
	}

	status, err := strconv.Atoi(match[6])
	if err != nil {
		return entry, err
	}

	var bytes int64
	hasBody := false
	if match[7] != "-" {
		bytes, err = strconv.ParseInt(match[7], 10, 64)
		if err != nil {
			return entry, err
		}
		hasBody = true
	}

	return Entry{
		RemoteHost: match[1],
		Ident:      emptyDash(match[2]),
		AuthUser:   emptyDash(match[3]),
		Time:       parsedTime,
		Method:     request[0],
		Path:       request[1],
		Proto:      request[2],
		Status:     status,
		Bytes:      bytes,
		HasBody:    hasBody,
	}, nil
}

type referenceError string

func (e referenceError) Error() string { return string(e) }

const (
	errReferenceNoMatch    referenceError = "reference parser: no match"
	errReferenceBadRequest referenceError = "reference parser: bad request"
)
