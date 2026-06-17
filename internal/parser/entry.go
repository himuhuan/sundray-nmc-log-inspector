package parser

import "time"

// Entry is one parsed Apache Common Log Format access log record.
type Entry struct {
	RemoteHost string
	Ident      string
	AuthUser   string
	Time       time.Time
	Method     string
	Path       string
	Proto      string
	Status     int
	Bytes      int64
	HasBody    bool
}
