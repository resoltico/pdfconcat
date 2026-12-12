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
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func normalizeRevocationHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	return strings.TrimSuffix(host, ".")
}

func allowedRevocationHostSet(hosts []string) map[string]bool {
	allowed := make(map[string]bool, len(hosts))
	for _, host := range hosts {
		if host = normalizeRevocationHost(host); host != "" {
			allowed[host] = true
		}
	}
	return allowed
}

func validateRevocationURL(u *url.URL) error {
	if u == nil {
		return errors.New("missing revocation URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("revocation URL scheme must be http or https: %s", u.Redacted())
	}
	if u.User != nil {
		return fmt.Errorf("revocation URL must not contain credentials: %s", u.Redacted())
	}
	if u.Hostname() == "" {
		return fmt.Errorf("revocation URL missing host: %s", u.Redacted())
	}
	return nil
}

func validateRevocationURLString(s string) error {
	u, err := url.Parse(s)
	if err != nil {
		return fmt.Errorf("parse revocation URL: %w", err)
	}
	return validateRevocationURL(u)
}
