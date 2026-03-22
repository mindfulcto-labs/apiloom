// Package exfiltration implements an outbound data exfiltration detection block.
// It scans API response bodies for secrets (API keys, tokens, high-entropy strings)
// and PII (email, SSN, credit card, phone) before responses reach consumers.
//
// Configurable action: "log" (detect and log), "block" (return 502), "redact" (mask in-place).
// Body size limit prevents scanning from impacting large binary payloads.
package exfiltration
