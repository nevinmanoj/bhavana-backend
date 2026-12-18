package school

import (
	"net/url"
	"testing"
)

func TestParseStudentFilterInEvent(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  *bool
	}{
		{"", nil},
		{"in_event=true", boolp(true)},
		{"in_event=false", boolp(false)},
	} {
		q, _ := url.ParseQuery(tc.query)
		f, errresp := parseStudentFilter(q)
		if errresp != nil {
			t.Fatalf("%q: unexpected error %v", tc.query, errresp)
		}
		switch {
		case tc.want == nil && f.InEvent != nil:
			t.Errorf("%q: InEvent = %v, want nil", tc.query, *f.InEvent)
		case tc.want != nil && (f.InEvent == nil || *f.InEvent != *tc.want):
			t.Errorf("%q: InEvent = %v, want %v", tc.query, f.InEvent, *tc.want)
		}
	}
}

func TestParseStudentFilterInEventInvalid(t *testing.T) {
	q, _ := url.ParseQuery("in_event=abc")
	_, errresp := parseStudentFilter(q)
	if errresp == nil || errresp.Param != "in_event" {
		t.Fatalf("got %v, want a bad request for in_event", errresp)
	}
}

func boolp(b bool) *bool { return &b }
