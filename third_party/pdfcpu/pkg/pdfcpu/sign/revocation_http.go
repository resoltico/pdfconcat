//go:build pdfcpu_network
// +build pdfcpu_network

/*
Copyright 2026 The pdfcpu Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package sign

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/pdfcpu/pdfcpu/internal/netutil"
)

const (
	defaultRevocationHTTPTimeout = 10 * time.Second
	maxRevocationRedirects       = 10
)

type revocationResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

type revocationDialer func(context.Context, string, string) (net.Conn, error)

func validateRevocationIPs(host string, ips []net.IPAddr, allowed map[string]bool) error {
	if len(ips) == 0 {
		return fmt.Errorf("revocation URL host does not resolve: %s", host)
	}
	if allowed[normalizeRevocationHost(host)] {
		return nil
	}
	for _, ip := range ips {
		if addr, ok := netip.AddrFromSlice(ip.IP); !ok || netutil.BlockedAddr(addr) {
			return fmt.Errorf("revocation URL resolves to disallowed address: %s", host)
		}
	}
	return nil
}

func revocationDialContext(
	resolver revocationResolver,
	dial revocationDialer,
	allowed map[string]bool,
) func(context.Context, string, string) (net.Conn, error) {
	return func(c context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := resolver.LookupIPAddr(c, host)
		if err != nil {
			return nil, err
		}
		if err := validateRevocationIPs(host, ips, allowed); err != nil {
			return nil, err
		}

		var errs []error
		for _, ip := range ips {
			target := net.JoinHostPort(ip.IP.String(), port)
			conn, err := dial(c, network, target)
			if err == nil {
				return conn, nil
			}
			errs = append(errs, err)
		}
		return nil, errors.Join(errs...)
	}
}

func revocationRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRevocationRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRevocationRedirects)
	}
	return validateRevocationURL(req.URL)
}

func revocationHTTPClient(timeout time.Duration, allowedHosts []string) *http.Client {
	if timeout <= 0 {
		timeout = defaultRevocationHTTPTimeout
	}
	dialer := &net.Dialer{Timeout: timeout}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           revocationDialContext(net.DefaultResolver, dialer.DialContext, allowedRevocationHostSet(allowedHosts)),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   timeout,
		ExpectContinueTimeout: time.Second,
		ResponseHeaderTimeout: timeout,
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: revocationRedirect,
	}
}

// newRevocationFetcher returns the HTTP revocation fetcher for this build.
func newRevocationFetcher(timeout time.Duration, allowedHosts []string) (revocationFetcher, error) {
	return httpRevocationFetcher(revocationHTTPClient(timeout, allowedHosts)), nil
}

// httpRevocationFetcher adapts an HTTP client to one bounded revocation exchange.
func httpRevocationFetcher(client *http.Client) revocationFetcher {
	return func(c context.Context, method revocationMethod, url, contentType string, body []byte) ([]byte, error) {
		httpMethod, verb := http.MethodGet, "fetch"
		var reader io.Reader
		if method == revocationPost {
			httpMethod, verb, reader = http.MethodPost, "send request to", bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(c, httpMethod, url, reader)
		if err != nil {
			return nil, fmt.Errorf("create request for %s: %w", url, err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		resp, err := client.Do(req)
		if err != nil {
			if contextErr := c.Err(); contextErr != nil {
				return nil, contextErr
			}
			return nil, fmt.Errorf("%s %s: %w", verb, url, err)
		}
		data, err := readAndCloseResponse(resp)
		if err != nil {
			return nil, fmt.Errorf("responder %s: %w", url, err)
		}
		return data, nil
	}
}

func readAndCloseResponseWithLimit(resp *http.Response, maxBytes int64) (bb []byte, err error) {
	if resp == nil {
		return nil, errors.New("missing response")
	}
	if resp.Body == nil {
		return nil, errors.New("missing response body")
	}
	if maxBytes <= 0 {
		return nil, fmt.Errorf("invalid response size limit: %d", maxBytes)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close response body: %w", closeErr))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %d", resp.StatusCode)
	}

	if resp.ContentLength > maxBytes {
		return nil, fmt.Errorf("%w: maximum %d bytes", errRevocationResponseTooLarge, maxBytes)
	}

	bb, err = io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if int64(len(bb)) > maxBytes {
		return nil, fmt.Errorf("%w: maximum %d bytes", errRevocationResponseTooLarge, maxBytes)
	}
	return bb, nil
}

func readAndCloseResponse(resp *http.Response) ([]byte, error) {
	return readAndCloseResponseWithLimit(resp, maxRevocationResponseBytes)
}
