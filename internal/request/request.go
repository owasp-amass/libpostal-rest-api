// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

// Package request reads a request to parse an address and holds it to what
// the parser is given: libpostal is C, and what it is asked to parse is
// text someone else wrote.
package request

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	// MaxBody is the most bytes read of one request.
	MaxBody = 16 << 10
	// MaxAddress is the most bytes of an address: no postal address is
	// longer, and the parser's time grows with it.
	MaxAddress = 1024
	// MaxOption is the most bytes of a language or a country.
	MaxOption = 16
)

// Request asks for an address to be parsed, as written in a language and a
// country when they are known.
type Request struct {
	Address  string `json:"addr"`
	Language string `json:"lang"`
	Country  string `json:"country"`
}

// Read reads the request in r, and returns it or the status and the reason
// it is refused with.
func Read(w http.ResponseWriter, r *http.Request) (Request, int, error) {
	var req Request

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return req, http.StatusRequestEntityTooLarge, errors.New("the request is too large")
		}
		return req, http.StatusBadRequest, errors.New("failed to read the request")
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return req, http.StatusBadRequest, errors.New("failed to extract the request")
	}
	if why := Check(req); why != "" {
		return req, http.StatusBadRequest, errors.New(why)
	}
	return req, http.StatusOK, nil
}

// Check returns why a request is not given to the parser, or "".
func Check(req Request) string {
	switch {
	case req.Address == "":
		return "an address must exist in the request"
	case len(req.Address) > MaxAddress:
		return "the address is too long"
	case !text(req.Address):
		return "the address is not text"
	case !option(req.Language):
		return "the language is not a language code"
	case !option(req.Country):
		return "the country is not a country code"
	}
	return ""
}

// text reports whether s is text a C string holds whole: valid UTF-8 with
// no NUL, which would end it early.
func text(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// option reports whether s is empty or a short code of letters, digits and
// hyphens, as a language (en, zh-hant) and a country (us) are.
func option(s string) bool {
	if len(s) > MaxOption {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
