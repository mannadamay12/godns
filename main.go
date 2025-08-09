package main

import (
	"fmt"
	"os"

	"github.com/mannadamay12/godns/conn"
	"github.com/mannadamay12/godns/query"
)

func main() {
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("usage: godns [domain] [A|NS|CNAME|MX|TXT]")
		fmt.Println("examples:")
		fmt.Println("  godns google.com A")
		fmt.Println("  godns example.com NS")
		fmt.Println("  godns github.com MX")
		return
	}

	// Validate domain name
	domain := args[0]
	if err := ValidateDomain(domain); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Validate and parse record type
	qtype, err := ValidateRecordType(args[1])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	var resultName string
	switch qtype {
	case query.A_TYPE:
		resultName = "IP"
	case query.NS_TYPE:
		resultName = "Name Server"
	case query.CNAME_TYPE:
		resultName = "CNAME"
	case query.MX_TYPE:
		resultName = "Mail Server"
	case query.TXT_TYPE:
		resultName = "Text"
	}

	fmt.Println("Fixed Root Server IP:", conn.A_ROOT_SERVER)
	fmt.Println()

	resp, err := conn.Resolve(domain, qtype)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if len(resp.Answers) == 0 {
		fmt.Println("No answers found for this query.")
		return
	}

	fmt.Println("Answers:")
	for _, ans := range resp.Answers {
		fmt.Println(resultName+":", ans.RData)
	}
}
