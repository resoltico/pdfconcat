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
	"net/url"
	"testing"
)

func TestValidateLinkURL(t *testing.T) {
	for _, tt := range []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{"HTTP", "http://example.com/path", false},
		{"UppercaseHTTP", "HTTP://example.com/path", false},
		{"HTTPS", "https://example.com/path", false},
		{"Credentials", "https://user:secret@example.com/path", true},
		{"File", "file:///tmp/data", true},
		{"MissingHost", "https:///path", true},
		{"LoopbackIPv4", "http://127.0.0.1/path", true},
		{"LoopbackIPv6", "http://[::1]/path", true},
		{"Private", "http://10.0.0.1/path", true},
		{"LinkLocal", "http://169.254.169.254/path", true},
		{"Shared", "http://100.64.0.1/path", true},
		{"NAT64Public", "http://[64:ff9b::808:808]/path", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.rawURL)
			if err != nil {
				t.Fatal(err)
			}
			err = validateLinkURL(u)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate URL: got %v, want error %t", err, tt.wantErr)
			}
		})
	}
}

func TestLinkRequestURLClassifiesSchemes(t *testing.T) {
	for _, tt := range []struct {
		name      string
		uri       string
		wantURL   string
		wantClass error
		wantErr   bool
	}{
		{"HTTP", "HTTP://example.com/path", "http://example.com/path", nil, false},
		{"HTTPS", "HTTPS://example.com/path", "https://example.com/path", nil, false},
		{"Normalized", "HTTPS://EXAMPLE.COM/path#section", "https://example.com/path", nil, false},
		{"Mail", "mailto:user@example.com", "", errLinkSchemeSkipped, true},
		{"FTP", "ftp://example.com/file", "", errLinkSchemeSkipped, true},
		{"Relative", "relative/path", "", errLinkSchemeSkipped, true},
		{"File", "file:///tmp/data", "", errLinkTargetBlocked, true},
		{"Data", "data:text/plain,hello", "", errLinkTargetBlocked, true},
		{"JavaScript", "javascript:alert(1)", "", errLinkTargetBlocked, true},
		{"VBScript", "vbscript:msgbox(1)", "", errLinkTargetBlocked, true},
		{"Private", "http://127.0.0.1/path", "", errLinkTargetBlocked, true},
		{"Malformed", "http://[::1", "", nil, true},
		{"MalformedEscape", "https://example.com/%zz", "", nil, true},
		{"ControlCharacter", "https://example.com/\x00", "", nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := linkRequestURL(tt.uri)
			if (err != nil) != tt.wantErr {
				t.Fatalf("got %v, want error %t", err, tt.wantErr)
			}
			if tt.wantClass != nil && !errors.Is(err, tt.wantClass) {
				t.Fatalf("got %v, want %v", err, tt.wantClass)
			}
			if got != tt.wantURL {
				t.Fatalf("request URL: got %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestLinkRequestURLResolvesCatalogBase(t *testing.T) {
	for _, tt := range []struct {
		name   string
		base   string
		target string
		want   string
	}{
		{
			name:   "relative path",
			base:   "https://Example.COM/docs/current/",
			target: "../guide?lang=en#intro",
			want:   "https://example.com/docs/guide?lang=en",
		},
		{
			name:   "network path",
			base:   "https://example.com/docs/",
			target: "//cdn.example.com/manual#page",
			want:   "https://cdn.example.com/manual",
		},
		{
			name:   "absolute target ignores base",
			base:   "http://127.0.0.1/private/",
			target: "HTTPS://Public.Example/path#section",
			want:   "https://public.example/path",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := linkRequestURLWithBase(tt.target, tt.base)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("resolved URI: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLinkRequestURLBlocksCatalogBase(t *testing.T) {
	for _, base := range []string{
		"http://127.0.0.1/private/",
		"file:///tmp/private/",
		"https://user:password@example.com/private/",
	} {
		if _, err := linkRequestURLWithBase("child", base); !errors.Is(err, errLinkTargetBlocked) {
			t.Fatalf("base %q: got %v, want blocked target", base, err)
		}
	}
}
