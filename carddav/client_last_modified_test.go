package carddav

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

// newLastModifiedTestServer serves alice, last modified at date, to an
// addressbook-query REPORT and to a GET.
func newLastModifiedTestServer(date string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "REPORT":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:" xmlns:card="urn:ietf:params:xml:ns:carddav">
  <d:response>
    <d:href>/contacts/alice.vcf</d:href>
    <d:propstat>
      <d:prop>
        <d:getlastmodified>%s</d:getlastmodified>
        <d:getetag>"abc"</d:getetag>
        <card:address-data>%s</card:address-data>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`, date, aliceData)
		case http.MethodGet:
			w.Header().Set("Content-Type", "text/vcard")
			w.Header().Set("Last-Modified", date)
			w.Write([]byte(aliceData))
		default:
			http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		}
	}))
}

func TestQueryAddressBookLastModified(t *testing.T) {
	for _, date := range lastModifiedTestDates {
		srv := newLastModifiedTestServer(date)
		c, err := NewClient(nil, srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		aos, err := c.QueryAddressBook(context.Background(), "/contacts/", &AddressBookQuery{})
		srv.Close()
		if err != nil {
			t.Errorf("getlastmodified: %s: QueryAddressBook() = %v", date, err)
			continue
		}
		if len(aos) != 1 {
			t.Errorf("getlastmodified: %s: got %d address objects, want 1", date, len(aos))
			continue
		}
		if !aos[0].ModTime.Equal(lastModifiedTestTime) {
			t.Errorf("getlastmodified: %s: ModTime = %v, want %v", date, aos[0].ModTime, lastModifiedTestTime)
		}
	}
}

func TestGetAddressObjectLastModified(t *testing.T) {
	for _, date := range lastModifiedTestDates {
		srv := newLastModifiedTestServer(date)
		c, err := NewClient(nil, srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		ao, err := c.GetAddressObject(context.Background(), "/contacts/alice.vcf")
		srv.Close()
		if err != nil {
			t.Errorf("Last-Modified: %s: GetAddressObject() = %v", date, err)
			continue
		}
		if !ao.ModTime.Equal(lastModifiedTestTime) {
			t.Errorf("Last-Modified: %s: ModTime = %v, want %v", date, ao.ModTime, lastModifiedTestTime)
		}
	}
}
