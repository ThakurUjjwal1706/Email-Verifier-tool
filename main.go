package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"net"
	"strings"
)
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("domain,hasMX,hasSPF,sprRecord,hasDMARC,dmarcRecord\n")

	for scanner.Scan() {
		checkDomain(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("could not read from stdin: ", err)
	}
} 

func checkDomain(domain string) {
	var hasMX, hasSPF, hasDMARC bool
	var spfRecord, dmarcRecord string

	// Check for MX records
	mxRecords, err := net.LookupMX(domain)
	if err == nil && len(mxRecords) > 0 {
		hasMX = true
	}

	// Check for SPF records
	spfRecords, err := net.LookupTXT(domain)
	if err == nil {
		for _, record := range spfRecords {
			if strings.HasPrefix(record, "v=spf1") {
				hasSPF = true
				spfRecord = record
				break
			}
		}
	}

	// Check for DMARC records
	dmarcRecords, err := net.LookupTXT("_dmarc." + domain)
	if err != nil {
		log.Printf("could not lookup DMARC record for %s: %v", domain, err)
	} 
	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			hasDMARC = true
			dmarcRecord = record
			break
		}
	}

	fmt.Printf("%s,%v,%v,%s,%v,%s\n", domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord)
}
