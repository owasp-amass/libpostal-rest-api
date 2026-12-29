// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func read(body string) (Request, int, error) {
	return Read(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/parse", strings.NewReader(body)))
}

func TestRead(t *testing.T) {
	req, status, err := read(`{"addr":"1200 Main Street, Utica, NY 13502","lang":"en","country":"us"}`)
	if err != nil || status != http.StatusOK || req.Address != "1200 Main Street, Utica, NY 13502" ||
		req.Language != "en" || req.Country != "us" {
		t.Fatalf("a request was read as %+v, %d, %v", req, status, err)
	}
	if _, status, err := read(`{"addr":"1200 Main Street"}`); err != nil || status != http.StatusOK {
		t.Errorf("an address alone: %d, %v", status, err)
	}

	for name, tc := range map[string]struct {
		body   string
		status int
	}{
		"no address":          {`{"lang":"en"}`, http.StatusBadRequest},
		"not JSON":            {`addr=1200 Main Street`, http.StatusBadRequest},
		"nothing":             {``, http.StatusBadRequest},
		"a long address":      {`{"addr":"` + strings.Repeat("a", MaxAddress+1) + `"}`, http.StatusBadRequest},
		"an address with NUL": {`{"addr":"1200 Main\u0000 Street"}`, http.StatusBadRequest},
		"a long language":     {`{"addr":"1200 Main Street","lang":"` + strings.Repeat("e", MaxOption+1) + `"}`, http.StatusBadRequest},
		"a country of words":  {`{"addr":"1200 Main Street","country":"united states"}`, http.StatusBadRequest},
		"a request too large": {`{"addr":"` + strings.Repeat("a", MaxBody) + `"}`, http.StatusRequestEntityTooLarge},
	} {
		if _, status, err := read(tc.body); err == nil || status != tc.status {
			t.Errorf("%s: answered %d, %v; want %d and a reason", name, status, err, tc.status)
		}
	}

	// the longest address that is taken
	if _, status, err := read(`{"addr":"` + strings.Repeat("a", MaxAddress) + `"}`); err != nil || status != http.StatusOK {
		t.Errorf("an address of %d bytes: %d, %v", MaxAddress, status, err)
	}
}

// Whatever a request holds, one that passes gives the parser text a C
// string holds whole, within the bounds.
func FuzzCheck(f *testing.F) {
	f.Add("1200 Main Street, Utica, NY 13502", "en", "us")
	f.Add("a\x00b", "", "")
	f.Add("\xff\xfe", "zh-hant", "TW")
	f.Add(strings.Repeat("é", MaxAddress/2)+"é", "e n", "u;s")
	f.Add("", "", "")

	f.Fuzz(func(t *testing.T, addr, lang, country string) {
		if Check(Request{Address: addr, Language: lang, Country: country}) != "" {
			return
		}
		if addr == "" || len(addr) > MaxAddress || !utf8.ValidString(addr) || strings.ContainsRune(addr, 0) {
			t.Fatalf("the address %q passed", addr)
		}
		for _, s := range []string{lang, country} {
			if len(s) > MaxOption || strings.ContainsAny(s, "\x00 \t\r\n;/\\\"'") {
				t.Fatalf("the option %q passed", s)
			}
		}
	})
}
