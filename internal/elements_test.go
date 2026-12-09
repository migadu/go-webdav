package internal

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
	"time"
)

// https://tools.ietf.org/html/rfc4918#section-9.6.2
const exampleDeleteMultistatusStr = `<?xml version="1.0" encoding="utf-8" ?>
<d:multistatus xmlns:d="DAV:">
  <d:response>
    <d:href>http://www.example.com/container/resource3</d:href>
    <d:status>HTTP/1.1 423 Locked</d:status>
    <d:error><d:lock-token-submitted/></d:error>
  </d:response>
</d:multistatus>`

func TestResponse_Err_error(t *testing.T) {
	r := strings.NewReader(exampleDeleteMultistatusStr)
	var ms MultiStatus
	if err := xml.NewDecoder(r).Decode(&ms); err != nil {
		t.Fatalf("Decode() = %v", err)
	}

	if len(ms.Responses) != 1 {
		t.Fatalf("expected 1 <response>, got %v", len(ms.Responses))
	}

	resp := ms.Responses[0]

	err := resp.Err()
	var httpErr *HTTPError
	if err == nil {
		t.Errorf("Multistatus.Get() returned a nil error, expected non-nil")
	} else if !errors.As(err, &httpErr) {
		t.Errorf("Multistatus.Get() = %T, expected an *HTTPError", err)
	} else if httpErr.Code != 423 {
		t.Errorf("HTTPError.Code = %v, expected 423", httpErr.Code)
	}
}

func TestTimeRoundTrip(t *testing.T) {
	now := Time(time.Now().UTC())
	want, err := now.MarshalText()
	if err != nil {
		t.Fatalf("could not marshal time: %+v", err)
	}

	var got Time
	err = got.UnmarshalText(want)
	if err != nil {
		t.Fatalf("could not unmarshal time: %+v", err)
	}

	raw, err := got.MarshalText()
	if err != nil {
		t.Fatalf("could not marshal back: %+v", err)
	}

	if got, want := raw, want; !bytes.Equal(got, want) {
		t.Fatalf("invalid round-trip:\ngot= %s\nwant=%s", got, want)
	}
}

func TestTime_UnmarshalText(t *testing.T) {
	want := time.Date(2026, time.February, 10, 17, 43, 31, 0, time.UTC)
	for _, s := range []string{
		"Tue, 10 Feb 2026 17:43:31 GMT",
		// The obsolete forms of an HTTP-date (RFC 9110 section 5.6.7)
		"Tuesday, 10-Feb-26 17:43:31 GMT",
		"Tue Feb 10 17:43:31 2026",
		// Out of spec, but sent by some servers: a numeric zone offset in
		// place of GMT, as Purelymail sends, ...
		"Tue, 10 Feb 2026 17:43:31 +0000",
		"Tue, 10 Feb 2026 18:43:31 +0100",
		"Tue, 10 Feb 2026 12:43:31 -0500",
		// ... and white space around the date in a property
		"\n    Tue, 10 Feb 2026 17:43:31 GMT\n  ",
	} {
		var got Time
		if err := got.UnmarshalText([]byte(s)); err != nil {
			t.Errorf("UnmarshalText(%q) = %v", s, err)
		} else if !time.Time(got).Equal(want) {
			t.Errorf("UnmarshalText(%q) = %v, want %v", s, time.Time(got), want)
		}
	}

	// Out of spec too: a day of one digit, as Java's
	// DateTimeFormatter.RFC_1123_DATE_TIME formats it
	want = time.Date(2026, time.February, 3, 17, 43, 31, 0, time.UTC)
	for _, s := range []string{
		"Tue, 3 Feb 2026 17:43:31 GMT",
		"Tue, 3 Feb 2026 17:43:31 +0000",
	} {
		var got Time
		if err := got.UnmarshalText([]byte(s)); err != nil {
			t.Errorf("UnmarshalText(%q) = %v", s, err)
		} else if !time.Time(got).Equal(want) {
			t.Errorf("UnmarshalText(%q) = %v, want %v", s, time.Time(got), want)
		}
	}

	for _, s := range []string{
		"",
		"yesterday",
		"Tue, 10 Feb 2026 17:43:31",
		"Tue, 10 Feb 2026 17:43:31 +01",
	} {
		var got Time
		if err := got.UnmarshalText([]byte(s)); err == nil {
			t.Errorf("UnmarshalText(%q) = %v, want an error", s, time.Time(got))
		}
	}
}

func TestETag_UnmarshalText(t *testing.T) {
	type args struct {
		b []byte
	}
	tests := []struct {
		name     string
		etag     ETag
		args     args
		wantErr  bool
		wantETag ETag
	}{
		{
			name: "double quoted string",
			etag: "",
			args: args{
				b: []byte("\"1692394723948\""),
			},
			wantErr:  false,
			wantETag: "1692394723948",
		},
		{
			name: "empty double quoted string",
			etag: "",
			args: args{
				b: []byte("\"\""),
			},
			wantErr:  false,
			wantETag: "",
		},
		{
			name: "unquoted string",
			etag: "",
			args: args{
				b: []byte("1692394723948"),
			},
			wantErr:  false,
			wantETag: "1692394723948",
		},
		{
			name: "empty string",
			etag: "",
			args: args{
				b: []byte(""),
			},
			wantErr:  false,
			wantETag: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.etag.UnmarshalText(tt.args.b); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalText() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.etag != tt.wantETag {
				t.Errorf("UnmarshalText() want %s, got %s", tt.wantETag, tt.etag)
			}
		})
	}
}

func TestETag_String(t *testing.T) {
	tests := []struct {
		name string
		etag ETag
		want string
	}{
		{
			name: "string with double-quote",
			etag: "162392347123",
			want: "\"162392347123\"",
		},
		{
			name: "empty string with double-quote",
			etag: "",
			want: "\"\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.etag.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestETag_UnmarshalAndMarshalText(t *testing.T) {
	tests := []struct {
		name string
		// initial ETag
		etag ETag
		// first value for ETag UnmarshalText
		unmarshalValue []byte
		// expected MarshalText() result after UnmarshalText()
		wantMarshalled []byte
		// expected UnmarshalText() result after MarshalText() with unmarshalValue
		wantUnmarshalledETag ETag
	}{
		{
			name:                 "string",
			etag:                 "",
			unmarshalValue:       []byte("162392347123"),
			wantMarshalled:       []byte("\"162392347123\""),
			wantUnmarshalledETag: "162392347123",
		},
		{
			name:                 "double-quoted",
			etag:                 "",
			unmarshalValue:       []byte("\"162392347123\""),
			wantMarshalled:       []byte("\"162392347123\""),
			wantUnmarshalledETag: "162392347123",
		},
		{
			name:                 "empty string",
			etag:                 "",
			unmarshalValue:       []byte(""),
			wantMarshalled:       []byte("\"\""),
			wantUnmarshalledETag: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.etag.UnmarshalText(tt.unmarshalValue); err != nil {
				t.Errorf("UnmarshalText() = %v", err)
			}

			m, err := tt.etag.MarshalText()
			if err != nil {
				t.Errorf("MarshalText() = %v", err)
			}

			if !bytes.Equal(m, tt.wantMarshalled) {
				t.Errorf("MarshalText() want %s, got %s", tt.wantMarshalled, m)
			}

			if err := tt.etag.UnmarshalText(m); err != nil {
				t.Errorf("UnmarshalText() got error after MarshalText() = %v", err)
			}

			if tt.etag != tt.wantUnmarshalledETag {
				t.Errorf("UnmarshalText() after MarshalText() want %s, got %s", tt.wantUnmarshalledETag, tt.etag)
			}
		})
	}
}

// RFC 7232 section 2.3: an opaque-tag is a quoted string without escapes, and
// a backslash is an ordinary character in it.
func TestETagNoEscapes(t *testing.T) {
	for _, s := range []string{`"a\b"`, `"日本"`, `"a\"`} {
		var etag ETag
		if err := etag.UnmarshalText([]byte(s)); err != nil {
			t.Errorf("UnmarshalText(%s) = %v", s, err)
			continue
		}
		if want := s[1 : len(s)-1]; string(etag) != want {
			t.Errorf("UnmarshalText(%s) = %q, want %q", s, string(etag), want)
		}
		if got := etag.String(); got != s {
			t.Errorf("String() = %s, want %s", got, s)
		}
	}
}

func TestETagMalformed(t *testing.T) {
	for _, s := range []string{`"abc`, `abc"`, `a"bc`} {
		var etag ETag
		if err := etag.UnmarshalText([]byte(s)); err == nil {
			t.Errorf("UnmarshalText(%s) = %q, want an error", s, string(etag))
		}
	}
}

// RFC 7232 section 2.3: entity-tag = [ weak ] opaque-tag, weak = "W/"
func TestETagWeak(t *testing.T) {
	var etag ETag
	if err := etag.UnmarshalText([]byte(`W/"xyzzy"`)); err != nil {
		t.Fatalf("UnmarshalText() = %v", err)
	}
	if !etag.IsWeak() {
		t.Errorf("ETag %q is not weak", string(etag))
	}
	if got, want := etag.String(), `W/"xyzzy"`; got != want {
		t.Errorf("String() = %s, want %s", got, want)
	}

	etag = "xyzzy"
	if etag.IsWeak() {
		t.Errorf("ETag %q is weak", string(etag))
	}
	if got, want := etag.String(), `"xyzzy"`; got != want {
		t.Errorf("String() = %s, want %s", got, want)
	}

	if err := etag.UnmarshalText([]byte(`W/"xyzzy`)); err == nil {
		t.Errorf("UnmarshalText(W/\"xyzzy) = %q, want an error", string(etag))
	}
}

// TestNewCurrentUserPrincipal checks the DAV:current-user-principal servers
// report: an href, or DAV:unauthenticated without an href (RFC 5397 section
// 3).
func TestNewCurrentUserPrincipal(t *testing.T) {
	for _, tc := range []struct {
		principalPath, want string
	}{
		{"/principals/me/", `<current-user-principal xmlns="DAV:"><href>/principals/me/</href></current-user-principal>`},
		{"", `<current-user-principal xmlns="DAV:"><unauthenticated></unauthenticated></current-user-principal>`},
	} {
		b, err := xml.Marshal(NewCurrentUserPrincipal(tc.principalPath))
		if err != nil {
			t.Fatalf("NewCurrentUserPrincipal(%q): %v", tc.principalPath, err)
		}
		if string(b) != tc.want {
			t.Errorf("NewCurrentUserPrincipal(%q) = %s, want %s", tc.principalPath, b, tc.want)
		}
	}
}
