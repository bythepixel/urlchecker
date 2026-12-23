package client

import (
	"io/ioutil"
	"net/http"
	"strings"
)

var httpClient = http.DefaultClient

// headerTransport adds a custom header to requests for hostname and its
// subdomains. Other hosts never receive it, so a secret value can't leak
// through a redirect or a third-party URL in a sitemap.
type headerTransport struct {
	hostname string
	name     string
	value    string
}

func (t headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	host := strings.ToLower(req.URL.Hostname())
	if host == t.hostname || strings.HasSuffix(host, "."+t.hostname) {
		req = req.Clone(req.Context())
		req.Header.Set(t.name, t.value)
	}

	return http.DefaultTransport.RoundTrip(req)
}

// SetHeader makes every following Fetch send a custom header to hostname and
// its subdomains. A port or a leading "www." in hostname is ignored.
func SetHeader(hostname, name, value string) {
	hostname = strings.ToLower(strings.Split(hostname, ":")[0])

	httpClient = &http.Client{
		Transport: headerTransport{
			hostname: strings.TrimPrefix(hostname, "www."),
			name:     name,
			value:    value,
		},
	}
}

// Fetch fetches a URL and returns information about the response.
func Fetch(url string) (int, string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return 0, "", err
	}

	return resp.StatusCode, string(body), nil
}
