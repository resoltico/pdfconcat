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

package primitives

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/log"
)

// imageBoxRemote holds the lazily created HTTP client of one PDF.
type imageBoxRemote struct{ client *http.Client }

func (pdf *PDF) imageBoxHTTPClient() *http.Client {
	if pdf.remote.client != nil {
		return pdf.remote.client
	}
	pdf.remote.client = &http.Client{
		Transport:     imageBoxTransport(time.Duration(pdf.Timeout) * time.Second),
		Timeout:       time.Duration(pdf.Timeout) * time.Second,
		CheckRedirect: imageBoxRedirect,
	}
	return pdf.remote.client
}

func imageBoxTransport(timeout time.Duration) *http.Transport {
	dialer := &net.Dialer{Timeout: timeout}
	return &http.Transport{
		DialContext:           imageBoxDialContext(dialer),
		Proxy:                 nil,
		ResponseHeaderTimeout: timeout,
		TLSHandshakeTimeout:   timeout,
	}
}

func imageBoxRedirect(req *http.Request, via []*http.Request) error {
	return validateImageBoxRemoteURL(req.URL)
}

func imageBoxDialContext(dialer *net.Dialer) func(context.Context, string, string) (net.Conn, error) {
	return func(c context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(c, host)
		if err != nil {
			return nil, err
		}
		if err := rejectImageBoxIPs(host, ips); err != nil {
			return nil, err
		}
		return dialer.DialContext(c, network, net.JoinHostPort(ips[0].IP.String(), port))
	}
}

func rejectImageBoxIPs(host string, ips []net.IPAddr) error {
	if len(ips) == 0 {
		return fmt.Errorf("image URL host does not resolve: %s", host)
	}
	for _, ip := range ips {
		addr, ok := netip.AddrFromSlice(ip.IP)
		if !ok {
			addr = netip.Addr{}
		}
		if err := rejectPrivateImageBoxAddr(host, addr); err != nil {
			return err
		}
	}
	return nil
}

// fetchImageBoxResource downloads an image box source over HTTP.
func (pdf *PDF) fetchImageBoxResource(src string, u *url.URL) (io.ReadCloser, error) {
	ib := struct{ Src string }{src}
	client := pdf.imageBoxHTTPClient()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", imageBoxUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		if e, ok := err.(net.Error); ok && e.Timeout() {
			if log.CLIEnabled() {
				log.CLI.Printf("timeout: %s\n", ib.Src)
			}
			return nil, err
		}
		if log.CLIEnabled() {
			log.CLI.Printf("%v: %s\n", err, ib.Src)
		}
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if log.CLIEnabled() {
			log.CLI.Printf("http status %d: %s\n", resp.StatusCode, ib.Src)
		}
		return nil, nil
	}
	return resp.Body, nil
}
