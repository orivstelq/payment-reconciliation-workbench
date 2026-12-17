package ingestion

import (
	"encoding/xml"
	"regexp"
	"strings"
	"time"
)

// StatementSource stays separate from BalanceChecks, which are committed to close snapshots.
type StatementSource struct {
	Statement       int
	ID              string `json:",omitempty"`
	Electronic      string `json:",omitempty"`
	Legal           string `json:",omitempty"`
	From            string `json:",omitempty"`
	To              string `json:",omitempty"`
	OpeningDate     string `json:",omitempty"`
	ClosingDate     string `json:",omitempty"`
	EntryCurrency   string `json:",omitempty"`
	AccountCurrency string `json:",omitempty"`
	Issue           string `json:",omitempty"`
}

var sequencePattern = regexp.MustCompile(`^[0-9]{1,18}$`)
var instantPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-](0[0-9]|1[0-3]):[0-5][0-9]|[+-]14:00)$`)

func instant(s string) time.Time {
	if !instantPattern.MatchString(s) {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil || t.Year() < 1900 {
		return time.Time{}
	}
	return t
}

func (s *StatementSource) read(decoder *xml.Decoder, start xml.StartElement, field *string) error {
	var raw struct {
		Text  string    `xml:",chardata"`
		Child *struct{} `xml:",any"`
	}
	if err := decoder.DecodeElement(&raw, &start); err != nil {
		return err
	}
	value := strings.TrimSpace(raw.Text)
	valid := false
	switch start.Name.Local {
	case "Id":
		valid = len(value) <= 35 && Ref(value) != ""
	case "ElctrncSeqNb", "LglSeqNb":
		valid = sequencePattern.MatchString(value)
	case "FrDtTm", "ToDtTm":
		valid = !instant(value).IsZero()
	case "Ccy":
		valid = len(value) == 3 && Ref(value) != ""
	}
	if !valid || *field != "" || raw.Child != nil {
		s.Issue = "Invalid or repeated statement field: " + start.Name.Local + "."
	} else {
		*field = value
	}
	return nil
}

// Booking dates can contradict a declared period but cannot establish one.
func (s *StatementSource) checkBooking(d camtDate) {
	if s.From == "" || s.To == "" {
		// A later FrToDt cannot validate an entry we have already streamed.
		if s.Issue == "" {
			s.Issue = "The reporting period was incomplete when the booking date was read."
		}
		return
	}
	if _, err := time.Parse(time.DateOnly, d.Date); err == nil && d.DateTime == "" && d.Date >= s.From[:10] && d.Date <= s.To[:10] {
		return
	}
	if t := instant(d.DateTime); d.Date == "" && !t.Before(instant(s.From)) && !t.After(instant(s.To)) {
		return
	}
	s.Issue = "Booking date outside the reporting period or incompatible date format."
}

func (c *camtControl) sourceInfo(ordinal int) StatementSource {
	s := c.source
	s.Statement = ordinal
	s.EntryCurrency = c.currency
	s.OpeningDate = balanceDate(c.opening)
	s.ClosingDate = balanceDate(c.closing)
	return s
}

func balanceDate(b *camtBalance) string {
	if b == nil {
		return ""
	}
	d := b.Date
	if d.Date != "" && d.DateTime == "" {
		if _, err := time.Parse(time.DateOnly, d.Date); err == nil {
			return d.Date
		}
	} else if d.Date == "" && !instant(d.DateTime).IsZero() {
		return d.DateTime
	}
	return ""
}
