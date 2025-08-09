package main

import (
	"net"
	"regexp"
	"strings"

	"github.com/mannadamay12/godns/query"
)

// ValidateDomain checks if a domain name is valid
func ValidateDomain(domain string) error {
	if domain == "" {
		return &ValidationError{
			Field:   "domain",
			Value:   domain,
			Message: "domain name cannot be empty",
		}
	}

	// Check for valid characters and structure
	domainRegex := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$`)
	if !domainRegex.MatchString(domain) {
		return &ValidationError{
			Field:   "domain",
			Value:   domain,
			Message: "domain name contains invalid characters or format",
		}
	}

	// Check length limits
	if len(domain) > 253 {
		return &ValidationError{
			Field:   "domain",
			Value:   domain,
			Message: "domain name too long (max 253 characters)",
		}
	}

	// Check individual label lengths
	labels := strings.Split(domain, ".")
	for _, label := range labels {
		if len(label) > 63 {
			return &ValidationError{
				Field:   "domain",
				Value:   domain,
				Message: "domain label too long (max 63 characters per label)",
			}
		}
	}

	return nil
}

// ValidateRecordType checks if a record type is supported
func ValidateRecordType(recordType string) (query.RecordType, error) {
	switch strings.ToUpper(recordType) {
	case "A":
		return query.A_TYPE, nil
	case "NS":
		return query.NS_TYPE, nil
	case "CNAME":
		return query.CNAME_TYPE, nil
	case "MX":
		return query.MX_TYPE, nil
	case "TXT":
		return query.TXT_TYPE, nil
	default:
		return 0, &ValidationError{
			Field:   "record_type",
			Value:   recordType,
			Message: "unsupported record type. Supported types: A, NS, CNAME, MX, TXT, PTR",
		}
	}
}

// ValidateIPAddress checks if an IP address is valid
func ValidateIPAddress(ip string) error {
	if ip == "" {
		return &ValidationError{
			Field:   "ip_address",
			Value:   ip,
			Message: "IP address cannot be empty",
		}
	}

	if net.ParseIP(ip) == nil {
		return &ValidationError{
			Field:   "ip_address",
			Value:   ip,
			Message: "invalid IP address format",
		}
	}

	return nil
}

// IsValidDomainName checks if a string looks like a valid domain name
func IsValidDomainName(s string) bool {
	return ValidateDomain(s) == nil
}

// IsValidIPAddress checks if a string looks like a valid IP address
func IsValidIPAddress(s string) bool {
	return ValidateIPAddress(s) == nil
}
