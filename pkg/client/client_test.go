package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const headerName = "X-Test-Token"

func echoHeader(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(r.Header.Get(headerName)))
}

func fetchBody(t *testing.T, url string) string {
	t.Helper()

	_, body, err := Fetch(url)
	if err != nil {
		t.Fatal(err)
	}

	return body
}

func resetClient(t *testing.T) {
	t.Cleanup(func() { httpClient = http.DefaultClient })
}

func TestFetchSendsNoHeaderByDefault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(echoHeader))
	defer server.Close()

	if body := fetchBody(t, server.URL); body != "" {
		t.Fatalf("expected no header, got %q", body)
	}
}

func TestFetchSendsHeaderToConfiguredHostname(t *testing.T) {
	resetClient(t)
	server := httptest.NewServer(http.HandlerFunc(echoHeader))
	defer server.Close()

	SetHeader(strings.TrimPrefix(server.URL, "http://"), headerName, "secret")

	if body := fetchBody(t, server.URL); body != "secret" {
		t.Fatalf("expected the header value, got %q", body)
	}
}

func TestFetchDoesNotSendHeaderToAnotherHostOnRedirect(t *testing.T) {
	resetClient(t)
	other := httptest.NewServer(http.HandlerFunc(echoHeader))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	server := httptest.NewServer(http.RedirectHandler(otherURL, http.StatusFound))
	defer server.Close()

	SetHeader("127.0.0.1", headerName, "secret")

	if body := fetchBody(t, server.URL); body != "" {
		t.Fatalf("header leaked to another host: %q", body)
	}
}

type recordingTransport struct{ value string }

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.value = req.Header.Get(headerName)
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

func TestHeaderHostMatching(t *testing.T) {
	resetClient(t)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })

	cases := []struct {
		hostname string
		url      string
		sent     bool
	}{
		{"example.com", "https://example.com/", true},
		{"example.com", "https://www.example.com/", true},
		{"www.example.com", "https://example.com/", true},
		{"Example.com", "https://EXAMPLE.com/", true},
		{"example.com", "https://notexample.com/", false},
		{"example.com", "https://example.com.evil.test/", false},
		{"staging.example.com", "https://www.example.com/", false},
	}

	for _, c := range cases {
		recorder := &recordingTransport{}
		http.DefaultTransport = recorder
		SetHeader(c.hostname, headerName, "secret")
		fetchBody(t, c.url)

		if sent := recorder.value == "secret"; sent != c.sent {
			t.Errorf("hostname %s, url %s: sent = %v, want %v", c.hostname, c.url, sent, c.sent)
		}
	}
}
