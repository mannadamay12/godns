# GoDNS

A simple, dig-like DNS client in Go.

Implements a DNS query generator and response parser in compliance with [RFC 1035](https://datatracker.ietf.org/doc/html/rfc1035).

Performs recursive queries through the DNS servers hierarchy, handles byte-level encoding, and domain name compression.

Currently supports `A`, `MX`, `CNAME`, `TXT`, and `NS` record types, 
and logs each step of the recursive resolution process.

## Features

- **Robust Error Handling**: Comprehensive error handling with custom error types, input validation, and detailed error messages
- **Network Resilience**: Exponential backoff retry logic with proper timeout handling
- **Input Validation**: Domain name format validation, record type validation, and bounds checking
- **DNS Error Code Support**: Proper interpretation of DNS server error responses (NXDOMAIN, server failures, etc.)
- **Recursive Resolution**: Follows the DNS hierarchy from root servers to authoritative servers
- **Multiple Record Types**: Support for A, NS, CNAME, MX, and TXT records

## Technical Details

### Error Handling Architecture

The application uses a comprehensive error handling system with three main error types:

- **DNSError**: DNS-specific errors with context (domain, server, error code)
- **ValidationError**: Input validation errors with field and value information
- **NetworkError**: Network-related errors with operation and address context

### Network Resilience

- **Exponential Backoff**: Retry logic with increasing timeouts (2s, 4s, 8s, 16s, 32s)
- **Connection Validation**: Proper UDP connection establishment with error handling
- **Response Validation**: Minimum buffer size checks and bounds validation
- **DNS Error Codes**: Proper interpretation of server responses (NXDOMAIN, server failures, etc.)

### Input Validation

- **Domain Name Validation**: Format checking, length limits, and character validation
- **Record Type Validation**: Supported type checking with helpful error messages
- **Bounds Checking**: Prevents buffer overruns and malformed packet handling

### Project Structure

```
godns/
├── main.go              # Entry point and CLI interface
├── errors.go            # Custom error type definitions
├── validation.go        # Input validation functions
├── conn/
│   └── conn.go         # Network communication and DNS resolution
├── query/
│   └── query.go        # DNS query packet generation
├── parser/
│   └── response_parser.go # DNS response parsing
├── go.mod              # Go module definition
└── README.md           # This file
```

## Building and Running

### Prerequisites

- Go 1.22.2 or later

### Build

```bash
go build .
```

### Run

```bash
./godns [domain] [record_type]
```

## Usage Examples

### Basic Usage

```bash
# Get IP address for a domain
./godns google.com A

# Get nameservers for a domain
./godns example.com NS

# Get mail servers for a domain
./godns github.com MX

# Get text records for a domain
./godns google.com TXT
```

### Example Output

```
./godns google.com A   
Fixed Root Server IP: 198.41.0.4

Querying: 198.41.0.4
Received TLD Server Address for "google.com": "l.gtld-servers.net"
Resolved IP: 192.41.162.30

Querying: 192.41.162.30
Received Authoritative Server Address for "google.com": "ns2.google.com"
Resolved IP: 216.239.34.10

Querying: 216.239.34.10
Answers:
IP: 142.251.37.206
```

```
./godns example.com NS
Fixed Root Server IP: 198.41.0.4

Querying: 198.41.0.4
Received TLD Server Address for "example.com": "l.gtld-servers.net"
Resolved IP: 192.41.162.30

Querying: 192.41.162.30
Received Authoritative Server Address for "example.com": "a.iana-servers.net"

name server IP not in packet
starting new query for: a.iana-servers.net
Querying: 198.41.0.4
Received TLD Server Address for "a.iana-servers.net": "m.gtld-servers.net"
Resolved IP: 192.55.83.30

Querying: 192.55.83.30
Received Authoritative Server Address for "a.iana-servers.net": "a.iana-servers.net"
Resolved IP: 199.43.135.53

Querying: 199.43.135.53
new query done, found name server IP

Resolved IP: 199.43.135.53

Querying: 199.43.135.53
Answers:
Name Server: a.iana-servers.net
Name Server: b.iana-servers.net
```

### Error Handling Examples

```
# Invalid domain name
./godns "invalid..domain" A
Error: validation error [domain]: domain name contains invalid characters or format (value: invalid..domain)

# Unsupported record type
./godns google.com INVALID
Error: validation error [record_type]: unsupported record type. Supported types: A, NS, CNAME, MX, TXT (value: INVALID)

# Non-existent domain
./godns nonexistentdomain12345.com A
Error: DNS error [DNS_ERROR]: name error (NXDOMAIN) (domain: nonexistentdomain12345.com, server: 192.41.162.30)
```

## TODO

- [ ] Add inverse queries support (PTR records).