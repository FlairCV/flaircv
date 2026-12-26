// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package emailutil

import (
	"fmt"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

// gmailDomains are the consumer Gmail domains. Gmail ignores dots in the local
// part and treats googlemail.com as gmail.com. Google Workspace domains do not
// ignore dots, so they are deliberately not listed here.
var gmailDomains = map[string]bool{
	"gmail.com":      true,
	"googlemail.com": true,
}

// Normalize trims surrounding whitespace and lowercases the address. It is the
// form stored in users.email and used for every lookup by email.
func Normalize(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateAndNormalize validates an email address and returns its normalized
// form (see Normalize).
//
// Rules:
//   - Must contain exactly one '@' with a non-empty local part and domain.
//   - '+' (sub-addressing) is allowed; Canonical maps it to the base mailbox
//     so one mailbox cannot hold several accounts.
func ValidateAndNormalize(email string) (string, error) {
	email = Normalize(email)
	if email == "" {
		return "", fmt.Errorf("%w: email is required", domain.ErrValidation)
	}

	localPart, domainPart, found := strings.Cut(email, "@")
	if !found || localPart == "" || domainPart == "" || strings.Contains(domainPart, "@") {
		return "", fmt.Errorf("%w: invalid email format", domain.ErrValidation)
	}

	if canonicalLocalPart(localPart, domainPart) == "" {
		return "", fmt.Errorf("%w: invalid email format", domain.ErrValidation)
	}

	return email, nil
}

// Canonical returns the mailbox identity of an address: two addresses with the
// same canonical form deliver to the same inbox. It is stored in
// users.email_canonical, which is unique.
//
//   - Lowercased.
//   - Everything from the first '+' in the local part is dropped (all domains).
//   - For gmail.com / googlemail.com, dots in the local part are removed and
//     the domain becomes gmail.com.
//
// The input should already be validated; an address without '@' is returned
// normalized but otherwise unchanged.
func Canonical(email string) string {
	email = Normalize(email)

	localPart, domainPart, found := strings.Cut(email, "@")
	if !found {
		return email
	}

	if gmailDomains[domainPart] {
		domainPart = "gmail.com"
	}

	return canonicalLocalPart(localPart, domainPart) + "@" + domainPart
}

// canonicalLocalPart strips the '+tag' and, for Gmail, the dots.
func canonicalLocalPart(localPart string, domainPart string) string {
	base, _, _ := strings.Cut(localPart, "+")
	if gmailDomains[domainPart] {
		base = strings.ReplaceAll(base, ".", "")
	}
	return base
}
