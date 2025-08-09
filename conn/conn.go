package conn

import (
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/mannadamay12/godns/parser"
	"github.com/mannadamay12/godns/query"
)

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

// Fixed Root DNS Servers addresses
// From: https://www.iana.org/domains/root/servers
const (
	A_ROOT_SERVER = "198.41.0.4"
)

func Resolve(domain string, qtype query.RecordType) (*parser.DNSResponse, error) {
	// Validate domain name
	if domain == "" {
		return nil, &DNSError{
			Code:    "INVALID_DOMAIN",
			Message: "domain name cannot be empty",
			Domain:  domain,
		}
	}

	queryPacket := query.GenerateDNSQuery(domain, qtype)
	serverToQuery := A_ROOT_SERVER
	maxIterations := 10 // Prevent infinite loops
	iteration := 0

	for iteration < maxIterations {
		iteration++
		fmt.Println("Querying:", serverToQuery)

		buf, err := SendDNSQuery(queryPacket, serverToQuery)
		if err != nil {
			return nil, &DNSError{
				Code:    "NETWORK_ERROR",
				Message: "failed to query DNS server",
				Domain:  domain,
				Server:  serverToQuery,
			}
		}

		// Validate response
		if len(buf) < 12 { // Minimum DNS header size
			return nil, &DNSError{
				Code:    "INVALID_RESPONSE",
				Message: "received invalid DNS response (too short)",
				Domain:  domain,
				Server:  serverToQuery,
			}
		}

		resp := parser.ParseDNSResponse(buf)

		// Check for DNS error response codes
		if resp.Header.Flags&0x000F != 0 {
			rcode := resp.Header.Flags & 0x000F
			var errorMsg string
			switch rcode {
			case 1:
				errorMsg = "format error"
			case 2:
				errorMsg = "server failure"
			case 3:
				errorMsg = "name error (NXDOMAIN)"
			case 4:
				errorMsg = "not implemented"
			case 5:
				errorMsg = "refused"
			default:
				errorMsg = fmt.Sprintf("unknown error code %d", rcode)
			}
			return nil, &DNSError{
				Code:    "DNS_ERROR",
				Message: errorMsg,
				Domain:  domain,
				Server:  serverToQuery,
			}
		}

		if resp.Header.ANcount > 0 {
			// answer found, return.
			return resp, nil
		}

		ns, nsIp := GetNameServerToQuery(resp)
		if len(resp.NameServers) == 0 || ns == "" {
			return nil, &DNSError{
				Code:    "NO_NAMESERVERS",
				Message: "no answer or name servers records found in packet",
				Domain:  domain,
				Server:  serverToQuery,
			}
		}

		if serverToQuery == A_ROOT_SERVER {
			fmt.Printf("Received TLD Server Address for \"%s\": \"%s\"", domain, ns)
		} else {
			fmt.Printf("Received Authoritative Server Address for \"%s\": \"%s\"", domain, ns)
		}
		fmt.Println()

		if nsIp == "" {
			fmt.Println()
			fmt.Println("name server IP not in packet")
			fmt.Println("starting new query for:", ns)

			nsResp, err := Resolve(ns, query.A_TYPE)
			if err != nil {
				return nil, &DNSError{
					Code:    "NAMESERVER_RESOLUTION_FAILED",
					Message: "failed to resolve nameserver IP",
					Domain:  domain,
					Server:  ns,
				}
			}

			if len(nsResp.Answers) == 0 {
				return nil, &DNSError{
					Code:    "NO_NAMESERVER_IP",
					Message: "no IP address found for nameserver",
					Domain:  domain,
					Server:  ns,
				}
			}

			nsIp = nsResp.Answers[0].RData
			fmt.Println("new query done, found name server IP")
			fmt.Println()
		}

		serverToQuery = nsIp
		fmt.Println("Resolved IP:", nsIp)
		fmt.Println()
	}

	return nil, &DNSError{
		Code:    "MAX_ITERATIONS",
		Message: "maximum resolution iterations reached (possible loop)",
		Domain:  domain,
	}
}

func SendDNSQuery(queryPacket []byte, serverAddr string) ([]byte, error) {
	// Validate server address
	if serverAddr == "" {
		return nil, &NetworkError{
			Operation: "dial",
			Address:   serverAddr,
			Message:   "server address cannot be empty",
		}
	}

	// Try to establish connection with proper error handling
	socket, err := net.Dial("udp", serverAddr+":53")
	if err != nil {
		return nil, &NetworkError{
			Operation: "dial",
			Address:   serverAddr,
			Message:   "failed to establish UDP connection",
			Original:  err,
		}
	}
	defer socket.Close()

	buf := make([]byte, 1024)
	var lastErr error

	// Retry logic with exponential backoff
	for attempt := 0; attempt < 5; attempt++ {
		// Set timeout with exponential backoff: 2s, 4s, 8s, 16s, 32s
		timeout := time.Duration(1<<attempt) * 2 * time.Second
		socket.SetDeadline(time.Now().Add(timeout))

		// Send query
		_, err = socket.Write(queryPacket)
		if err != nil {
			lastErr = &NetworkError{
				Operation: "write",
				Address:   serverAddr,
				Message:   "failed to send DNS query",
				Original:  err,
			}
			continue
		}

		// Read response
		n, err := socket.Read(buf)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				lastErr = &NetworkError{
					Operation: "read",
					Address:   serverAddr,
					Message:   "timeout waiting for DNS response",
					Original:  err,
				}
			} else {
				lastErr = &NetworkError{
					Operation: "read",
					Address:   serverAddr,
					Message:   "failed to read DNS response",
					Original:  err,
				}
			}
			continue
		}

		// Success - return the response
		return buf[:n], nil
	}

	// All attempts failed
	return nil, lastErr
}

func GetNameServerToQuery(resp *parser.DNSResponse) (string, string) {
	for _, ar := range resp.AdditionalRecords {
		if ar.Type_ == query.A_TYPE {
			return ar.DomainName, ar.RData
		}
	}

	for _, nsRecord := range resp.NameServers {
		if nsRecord.RData != "" {
			return nsRecord.RData, ""
		}
	}

	return "", ""
}
