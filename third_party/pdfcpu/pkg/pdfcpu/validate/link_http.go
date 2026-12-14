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

package validate

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/pdfcpu/pdfcpu/internal/contextutil"
	"github.com/pdfcpu/pdfcpu/internal/netutil"
	"github.com/pdfcpu/pdfcpu/pkg/log"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

const (
	defaultLinkHTTPTimeout        = 10 * time.Second
	maxLinkRedirects              = 10
	maxLinkResponseHeaderBytes    = 1 << 20
	maxLinkConnectionsPerHost     = 1
	maxLinkIdleConnections        = 1
	maxLinkIdleConnectionsPerHost = 1
	// maxLinkHTTPRequests caps all transport attempts, including redirects, for one document.
	maxLinkHTTPRequests = 100
)

var errLinkRequestLimit = errors.New("HTTP request limit reached")

type linkResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

type linkDialer func(context.Context, string, string) (net.Conn, error)

type linkRequestBudgetTransport struct {
	mu        sync.Mutex
	remaining int
	transport http.RoundTripper
}

func newLinkRequestBudgetTransport(transport http.RoundTripper, limit int) *linkRequestBudgetTransport {
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &linkRequestBudgetTransport{remaining: limit, transport: transport}
}

func (tr *linkRequestBudgetTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.mu.Lock()
	if tr.remaining <= 0 {
		tr.mu.Unlock()
		return nil, errLinkRequestLimit
	}
	tr.remaining--
	tr.mu.Unlock()
	return tr.transport.RoundTrip(req)
}

func (tr *linkRequestBudgetTransport) CloseIdleConnections() {
	if transport, ok := tr.transport.(interface{ CloseIdleConnections() }); ok {
		transport.CloseIdleConnections()
	}
}

func validateLinkIPs(host string, ips []net.IPAddr) error {
	if len(ips) == 0 {
		return fmt.Errorf("link URL host does not resolve: %s", host)
	}
	for _, ip := range ips {
		if addr, ok := netip.AddrFromSlice(ip.IP); !ok || netutil.BlockedAddr(addr) {
			return fmt.Errorf("%w: URL resolves to disallowed address: %s", errLinkTargetBlocked, host)
		}
	}
	return nil
}

func linkDialContext(resolver linkResolver, dial linkDialer) func(context.Context, string, string) (net.Conn, error) {
	return func(c context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := resolver.LookupIPAddr(c, host)
		if err != nil {
			return nil, err
		}
		if err := validateLinkIPs(host, ips); err != nil {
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

func linkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxLinkRedirects {
		return fmt.Errorf("stopped after %d redirects", maxLinkRedirects)
	}
	return validateLinkURL(req.URL)
}

func linkHTTPTransport(timeout time.Duration, dialContext func(context.Context, string, string) (net.Conn, error)) *http.Transport {
	return &http.Transport{
		Proxy:                  nil,
		DialContext:            dialContext,
		ForceAttemptHTTP2:      true,
		DisableCompression:     true,
		MaxIdleConns:           maxLinkIdleConnections,
		MaxIdleConnsPerHost:    maxLinkIdleConnectionsPerHost,
		MaxConnsPerHost:        maxLinkConnectionsPerHost,
		IdleConnTimeout:        90 * time.Second,
		TLSHandshakeTimeout:    timeout,
		ExpectContinueTimeout:  time.Second,
		ResponseHeaderTimeout:  timeout,
		MaxResponseHeaderBytes: maxLinkResponseHeaderBytes,
	}
}

func linkHTTPClient(timeout time.Duration) http.Client {
	if timeout <= 0 {
		timeout = defaultLinkHTTPTimeout
	}
	dialer := &net.Dialer{Timeout: timeout}
	transport := linkHTTPTransport(timeout, linkDialContext(net.DefaultResolver, dialer.DialContext))
	return http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: linkRedirect,
	}
}

// checkForBrokenLinksUsing assesses links with an injected HTTP client.
func checkForBrokenLinksUsing(c context.Context, ctx *model.Context, client http.Client) error {
	return assessLinks(c, ctx, func(c context.Context, ctx *model.Context, pages []int) (bool, error) {
		return checkLinks(c, ctx.XRefTable, client, pages)
	})
}

// checkLinksOnline checks retained links over HTTP within the request budget.
func checkLinksOnline(c context.Context, ctx *model.Context, pages []int) (bool, error) {
	client := linkHTTPClient(time.Duration(ctx.Timeout) * time.Second)
	return checkLinks(c, ctx.XRefTable, client, pages)
}

func linkRequestFailure(err error) linkCheckResult {
	status := "s"
	category := linkResultNetworkError
	if errors.Is(err, errLinkTargetBlocked) {
		status = "b"
		category = linkResultBlocked
	} else if e, ok := err.(net.Error); ok && e.Timeout() {
		status = "t"
		category = linkResultTimeout
	}
	return linkCheckResult{status: status, category: category, reason: err.Error()}
}

func linkRequestLimit(limit int) linkCheckResult {
	reason := fmt.Sprintf("HTTP request limit reached (%d)", limit)
	return linkCheckResult{status: "k", category: linkResultSkipped, reason: reason}
}

func linkHTTPResult(res *http.Response) linkCheckResult {
	reason := res.Status
	if res.StatusCode == http.StatusOK {
		if reason == "" {
			reason = "200 OK"
		}
		return linkCheckResult{category: linkResultOK, httpStatus: res.StatusCode, reason: reason}
	}
	if reason == "" {
		reason = fmt.Sprintf("HTTP status %d", res.StatusCode)
	}
	return linkCheckResult{
		status:     strconv.Itoa(res.StatusCode),
		category:   linkResultHTTPStatus,
		httpStatus: res.StatusCode,
		reason:     reason,
	}
}

func checkLinks(c context.Context, xRefTable *model.XRefTable, client http.Client, pages []int) (bool, error) {
	return checkLinksWithLimit(c, xRefTable, client, pages, maxLinkHTTPRequests)
}

func checkLink(c context.Context, xRefTable *model.XRefTable, client *http.Client, checked map[string]linkCheckResult, page int, uri string, requestLimit int) (bool, error) {
	target, valid := decodeLinkTarget(xRefTable.URIs[page][uri])
	if !valid {
		skippedInvalidLinkTarget().record(xRefTable, page, uri)
		return true, nil
	}
	if target.kind == linkTargetFile || target.kind == linkTargetExecutable {
		skippedExternalTarget(target).record(xRefTable, page, uri)
		return true, nil
	}
	requestURI, err := linkTargetRequestURL(xRefTable, uri, target)
	if err != nil {
		linkURLFailure(err).record(xRefTable, page, uri)
		return true, nil
	}
	if target.kind == linkTargetURIReference {
		skippedURIReference(target).record(xRefTable, page, uri)
		return true, nil
	}
	if result, ok := checked[requestURI]; ok {
		result.record(xRefTable, page, uri)
		return result.failed(), nil
	}
	req, err := http.NewRequestWithContext(c, http.MethodGet, requestURI, nil)
	if err != nil {
		result := linkURLFailure(err)
		checked[requestURI] = result
		result.record(xRefTable, page, uri)
		return true, nil
	}
	res, err := client.Do(req)
	if err != nil {
		if cancelErr := contextutil.Check(c); cancelErr != nil {
			return false, cancelErr
		}
		result := linkRequestFailure(err)
		if errors.Is(err, errLinkRequestLimit) {
			result = linkRequestLimit(requestLimit)
		}
		checked[requestURI] = result
		result.record(xRefTable, page, uri)
		return true, nil
	}
	result := linkHTTPResult(res)
	res.Body.Close()
	checked[requestURI] = result
	result.record(xRefTable, page, uri)
	return result.failed(), nil
}

func checkLinksWithLimit(c context.Context, xRefTable *model.XRefTable, client http.Client, pages []int, requestLimit int) (bool, error) {
	client.Transport = newLinkRequestBudgetTransport(client.Transport, requestLimit)
	checked := map[string]linkCheckResult{}
	var httpErr bool
	for _, page := range pages {
		for _, uri := range slices.Sorted(maps.Keys(xRefTable.URIs[page])) {
			if err := contextutil.Check(c); err != nil {
				return httpErr, err
			}
			if log.CLIEnabled() {
				log.CLI.Print(".")
			}
			failed, err := checkLink(c, xRefTable, &client, checked, page, uri, requestLimit)
			if err != nil {
				return httpErr, err
			}
			if failed {
				httpErr = true
			}
		}
	}
	return httpErr, nil
}
