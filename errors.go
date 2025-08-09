package main

import "fmt"

// DNSError represents DNS-specific errors
type DNSError struct {
	Code    string
	Message string
	Domain  string
	Server  string
}

func (e *DNSError) Error() string {
	if e.Server != "" {
		return fmt.Sprintf("DNS error [%s]: %s (domain: %s, server: %s)", e.Code, e.Message, e.Domain, e.Server)
	}
	return fmt.Sprintf("DNS error [%s]: %s (domain: %s)", e.Code, e.Message, e.Domain)
}

// ValidationError represents input validation errors
type ValidationError struct {
	Field   string
	Value   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error [%s]: %s (value: %s)", e.Field, e.Message, e.Value)
}

// NetworkError represents network-related errors
type NetworkError struct {
	Operation string
	Address   string
	Message   string
	Original  error
}

func (e *NetworkError) Error() string {
	if e.Original != nil {
		return fmt.Sprintf("network error [%s]: %s (address: %s) - %v", e.Operation, e.Message, e.Address, e.Original)
	}
	return fmt.Sprintf("network error [%s]: %s (address: %s)", e.Operation, e.Message, e.Address)
}

// Common error codes
const (
	ErrInvalidDomain     = "INVALID_DOMAIN"
	ErrInvalidRecordType = "INVALID_RECORD_TYPE"
	ErrNoAnswer          = "NO_ANSWER"
	ErrNoNameServers     = "NO_NAMESERVERS"
	ErrTimeout           = "TIMEOUT"
	ErrConnectionFailed  = "CONNECTION_FAILED"
	ErrInvalidResponse   = "INVALID_RESPONSE"
)
