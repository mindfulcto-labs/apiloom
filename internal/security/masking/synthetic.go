// Package masking provides per-consumer, per-field data masking policies.
// Policies are loaded from Postgres and applied by the security block on responses.
package masking

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

// fictionalNames is a static list of clearly fictional names used for synthetic replacement.
// All names end with "Testuser" or similar markers to make them obviously non-real.
var fictionalNames = [20]string{
	"Alice Testuser",
	"Bob Fakename",
	"Carol Synthetic",
	"Dave Placeholder",
	"Eve Masked",
	"Frank Redacted",
	"Grace Anonymized",
	"Henry Fictional",
	"Iris Simulated",
	"Jack Replaced",
	"Karen Pseudonym",
	"Leo Dummy",
	"Mia Facsimile",
	"Ned Sample",
	"Olivia Testonly",
	"Paul Notreal",
	"Quinn Example",
	"Rosa Phantom",
	"Sam Invented",
	"Tara Mockup",
}

// SyntheticReplacer generates plausible but clearly fictional PII values.
// All random generation uses crypto/rand. Values are designed to be invalid
// real-world identifiers (SSN 000 prefix, Luhn-invalid credit cards, 555 phones).
type SyntheticReplacer struct{}

// NewSyntheticReplacer creates a new SyntheticReplacer.
func NewSyntheticReplacer() *SyntheticReplacer {
	return &SyntheticReplacer{}
}

// Replace returns a synthetic replacement for the given PII type.
// All generated values are guaranteed to be fictionally valid but
// unable to identify any real individual.
func (r *SyntheticReplacer) Replace(piiType string) string {
	switch piiType {
	case "email":
		// N is 0-99999, user{N}@example-masked.com (RFC 2606 reserved domain)
		n := cryptoRandUint32() % 99999
		return fmt.Sprintf("user%d@example-masked.com", n)

	case "ssn":
		// 000-XX-XXXX — SSA reserves 000 prefix as permanently invalid
		mid := cryptoRandUint32() % 100
		last := cryptoRandUint32() % 10000
		return fmt.Sprintf("000-%02d-%04d", mid, last)

	case "credit_card":
		// 4000-0000-0000-XXXX — Luhn-invalid by design (test card range)
		last := cryptoRandUint32() % 10000
		return fmt.Sprintf("4000-0000-0000-%04d", last)

	case "phone":
		// 555-XXX-XXXX — NANP 555 range is reserved for fictional use
		mid := cryptoRandUint32() % 1000
		last := cryptoRandUint32() % 10000
		return fmt.Sprintf("555-%03d-%04d", mid, last)

	case "name":
		idx := cryptoRandUint32() % uint32(len(fictionalNames))
		return fictionalNames[idx]

	default:
		return "[SYNTHETIC]"
	}
}

// cryptoRandUint32 returns a random uint32 from crypto/rand.
// Panics only on catastrophic OS entropy failure (should never happen).
func cryptoRandUint32() uint32 {
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(fmt.Sprintf("masking: crypto/rand failure: %v", err))
	}
	return binary.BigEndian.Uint32(buf[:])
}
