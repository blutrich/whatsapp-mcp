package main

// Pairing by phone number: with WHATSAPP_PAIR_PHONE set, the bridge asks
// WhatsApp for an eight-character code instead of drawing a QR code. The user
// types it on their phone under Linked devices > Link with phone number
// instead. This is the way to pair when the bridge's screen is on that phone.

import (
	"fmt"
	"strings"
)

// pairPhoneNumber returns the number in the form WhatsApp expects: digits
// only, with the country code and no leading plus or zeros.
func pairPhoneNumber(raw string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(raw))
	cleaned = strings.TrimPrefix(cleaned, "+")
	if len(cleaned) < 8 || len(cleaned) > 15 || strings.HasPrefix(cleaned, "0") {
		return "", fmt.Errorf("WHATSAPP_PAIR_PHONE must be a full international number, for example 972501234567")
	}
	for _, r := range cleaned {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("WHATSAPP_PAIR_PHONE must contain digits only")
		}
	}
	return cleaned, nil
}
