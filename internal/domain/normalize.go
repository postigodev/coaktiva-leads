package domain

import (
	"strings"
)

func NormalizePhone(value string) (string, bool) {
	cleaned := strings.TrimSpace(value)
	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	cleaned = replacer.Replace(cleaned)
	if cleaned == "" {
		return "", false
	}

	if strings.HasPrefix(cleaned, "+5939") && len(cleaned) == len("+593991234567") && allDigits(cleaned[1:]) {
		return cleaned, true
	}

	if strings.HasPrefix(cleaned, "5939") && len(cleaned) == len("593991234567") && allDigits(cleaned) {
		return "+" + cleaned, true
	}

	if strings.HasPrefix(cleaned, "09") && len(cleaned) == len("0991234567") && allDigits(cleaned) {
		return "+593" + cleaned[1:], true
	}

	return "", false
}

func NormalizeEmail(value string) (string, bool) {
	cleaned := strings.ToLower(strings.TrimSpace(value))
	if cleaned == "" {
		return "", false
	}

	at := strings.LastIndex(cleaned, "@")
	if at <= 0 || at != strings.Index(cleaned, "@") || at == len(cleaned)-1 {
		return "", false
	}

	local := cleaned[:at]
	domain := cleaned[at+1:]
	if strings.ContainsAny(local, " \t\r\n") || strings.ContainsAny(domain, " \t\r\n") {
		return "", false
	}
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || !strings.Contains(domain, ".") {
		return "", false
	}

	parts := strings.Split(domain, ".")
	for _, part := range parts {
		if part == "" {
			return "", false
		}
	}

	return cleaned, true
}

func allDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
