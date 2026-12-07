package helper

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	// WIBZoneName is the IANA timezone name for UTC+7 (Western Indonesian Time).
	WIBZoneName = "Asia/Jakarta"
	// WIBOffsetSeconds is +7 hours in seconds.
	WIBOffsetSeconds = 7 * 60 * 60
)

var wibLocation = loadWIBLocation()

func loadWIBLocation() *time.Location {
	loc, err := time.LoadLocation(WIBZoneName)
	if err != nil {
		return time.FixedZone("WIB", WIBOffsetSeconds)
	}
	return loc
}

// WIBLocation returns the Asia/Jakarta (UTC+7) *time.Location.
func WIBLocation() *time.Location {
	return wibLocation
}

// NowWIB returns the current time in UTC+7 (Asia/Jakarta).
func NowWIB() time.Time {
	return time.Now().In(wibLocation)
}

// ToWIB converts any time.Time into UTC+7 (Asia/Jakarta).
func ToWIB(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.In(wibLocation)
}

// FormatWIB formats a time.Time in UTC+7 using RFC3339 (e.g. 2026-11-28T14:50:00+07:00).
func FormatWIB(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(wibLocation).Format(time.RFC3339)
}

// FormatWIBLayout formats a time.Time in UTC+7 using a custom Go time layout.
func FormatWIBLayout(t time.Time, layout string) string {
	if t.IsZero() {
		return ""
	}
	return t.In(wibLocation).Format(layout)
}

// WIBTime wraps time.Time so JSON responses always serialize in UTC+7 (+07:00)
// directly for frontend consumption.
type WIBTime struct {
	time.Time
}

// NewWIBTime wraps a time.Time converted to UTC+7.
func NewWIBTime(t time.Time) WIBTime {
	return WIBTime{Time: ToWIB(t)}
}

// NowWIBTime returns the current time wrapped as WIBTime (UTC+7).
func NowWIBTime() WIBTime {
	return WIBTime{Time: NowWIB()}
}

// MarshalJSON serializes WIBTime in RFC3339 with +07:00 offset.
func (w WIBTime) MarshalJSON() ([]byte, error) {
	if w.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(w.Time.In(wibLocation).Format(time.RFC3339))
}

// UnmarshalJSON parses an RFC3339 timestamp and converts it to UTC+7.
func (w *WIBTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" || string(data) == `""` {
		w.Time = time.Time{}
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invalid time format: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return fmt.Errorf("parse RFC3339 time: %w", err)
	}
	w.Time = ToWIB(parsed)
	return nil
}
