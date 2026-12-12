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
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"

	"github.com/pdfcpu/pdfcpu/internal/netutil"
)

var (
	errLinkSchemeSkipped = errors.New("URI scheme is not checked")
	errLinkTargetBlocked = errors.New("link target blocked by security policy")
)

func validateLinkURL(u *url.URL) error {
	if u == nil {
		return errors.New("missing link URL")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: URL scheme must be http or https: %s", errLinkTargetBlocked, u.Redacted())
	}
	if u.User != nil {
		return fmt.Errorf("%w: URL must not contain credentials: %s", errLinkTargetBlocked, u.Redacted())
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("link URL missing host: %s", u.Redacted())
	}
	if addr, err := netip.ParseAddr(host); err == nil && netutil.BlockedAddr(addr) {
		return fmt.Errorf("%w: URL resolves to disallowed address: %s", errLinkTargetBlocked, host)
	}
	return nil
}

func blockedLinkScheme(scheme string) bool {
	switch scheme {
	case "data", "file", "javascript", "vbscript":
		return true
	}
	return false
}

func normalizeLinkRequestURL(u *url.URL) (string, error) {
	scheme := strings.ToLower(u.Scheme)
	if blockedLinkScheme(scheme) {
		return "", fmt.Errorf("%w: URL scheme %q", errLinkTargetBlocked, scheme)
	}
	if scheme == "" {
		return "", fmt.Errorf("%w: relative URI", errLinkSchemeSkipped)
	}
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("%w: URL scheme %q", errLinkSchemeSkipped, scheme)
	}
	u.Scheme = scheme
	if err := validateLinkURL(u); err != nil {
		return "", err
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	u.RawFragment = ""
	return u.String(), nil
}

func linkRequestURLWithBase(s, base string) (string, error) {
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("parse link URL: %w", err)
	}
	if u.IsAbs() || base == "" {
		return normalizeLinkRequestURL(u)
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse catalog base URI: %w", err)
	}
	if _, err := normalizeLinkRequestURL(baseURL); err != nil {
		return "", fmt.Errorf("catalog base URI: %w", err)
	}
	return normalizeLinkRequestURL(baseURL.ResolveReference(u))
}

func linkRequestURL(s string) (string, error) {
	return linkRequestURLWithBase(s, "")
}

func redactedLinkURI(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		// File specifications need not be URIs. Without @ there can be no URI userinfo.
		if !strings.Contains(s, "@") {
			return s
		}
		// A malformed URI may contain credentials that cannot be reliably isolated.
		return "[invalid URI]"
	}
	if u.User == nil {
		return s
	}
	return u.Redacted()
}
