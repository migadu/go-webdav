package caldav

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// lastModifiedTestDates are forms of lastModifiedTestTime which servers send
// in the getlastmodified property and the Last-Modified header field.
var lastModifiedTestDates = []string{
	"Tue, 10 Feb 2026 17:43:31 GMT",
	// Out of spec, but sent by some servers such as Purelymail
	"Tue, 10 Feb 2026 17:43:31 +0000",
	"Tue, 10 Feb 2026 18:43:31 +0100",
}

var lastModifiedTestTime = time.Date(2026, time.February, 10, 17, 43, 31, 0, time.UTC)

// newLastModifiedTestServer serves an event, last modified at date, to a
// calendar-query REPORT and to a GET.
func newLastModifiedTestServer(date string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "REPORT":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:" xmlns:cal="urn:ietf:params:xml:ns:caldav">
  <d:response>
    <d:href>/cal/etag.ics</d:href>
    <d:propstat>
      <d:prop>
        <d:getlastmodified>%s</d:getlastmodified>
        <d:getetag>"abc"</d:getetag>
        <cal:calendar-data>%s</cal:calendar-data>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`, date, etagTestCalendar)
		case http.MethodGet:
			w.Header().Set("Content-Type", "text/calendar")
			w.Header().Set("Last-Modified", date)
			w.Write([]byte(etagTestCalendar))
		default:
			http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		}
	}))
}

func TestQueryCalendarLastModified(t *testing.T) {
	for _, date := range lastModifiedTestDates {
		srv := newLastModifiedTestServer(date)
		c, err := NewClient(nil, srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		cos, err := c.QueryCalendar(context.Background(), "/cal/", &CalendarQuery{
			CompFilter: CompFilter{Name: "VCALENDAR"},
		})
		srv.Close()
		if err != nil {
			t.Errorf("getlastmodified: %s: QueryCalendar() = %v", date, err)
			continue
		}
		if len(cos) != 1 {
			t.Errorf("getlastmodified: %s: got %d calendar objects, want 1", date, len(cos))
			continue
		}
		if !cos[0].ModTime.Equal(lastModifiedTestTime) {
			t.Errorf("getlastmodified: %s: ModTime = %v, want %v", date, cos[0].ModTime, lastModifiedTestTime)
		}
	}
}

func TestGetCalendarObjectLastModified(t *testing.T) {
	for _, date := range lastModifiedTestDates {
		srv := newLastModifiedTestServer(date)
		c, err := NewClient(nil, srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		co, err := c.GetCalendarObject(context.Background(), "/cal/etag.ics")
		srv.Close()
		if err != nil {
			t.Errorf("Last-Modified: %s: GetCalendarObject() = %v", date, err)
			continue
		}
		if !co.ModTime.Equal(lastModifiedTestTime) {
			t.Errorf("Last-Modified: %s: ModTime = %v, want %v", date, co.ModTime, lastModifiedTestTime)
		}
	}
}
