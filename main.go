package main

import (
	banner "GOPROJECTS/Banner"
	domaininformation "GOPROJECTS/DomainInformation"
	subdomainfounder "GOPROJECTS/SubdomainFounder"
	"fmt"
	"time"

	port "GOPROJECTS/PORTSCAN"

	"github.com/fatih/color"
)

func InputData() string {
	color.New(color.FgCyan).Print("1. Domain Information\n2. Subdomain Finder\n3. Port Scanner\n4. Exit\n\nEnter your choice: ")
	var input string
	fmt.Scanln(&input)
	return input
}
func main() {
	banner.ShowBanner()

	for {
		input := InputData()

		switch input {
		case "1":
			var domain string
			banner.Loading()
			banner.Type("Domain Information", color.New(color.FgRed, color.Bold))

			color.New(color.FgHiWhite).Print("Enter domain name: ")
			fmt.Scanln(&domain)

			domaininformation.Lookup(domain)
			return
		case "2":
			var domain string
			banner.Loading()
			banner.Type("Subdomain Finder", color.New(color.FgRed, color.Bold))

			color.New(color.FgHiWhite).Print("Enter domain name: ")
			fmt.Scanln(&domain)

			subdomainfounder.ScanSubs(domain)
			return
		case "3":
			banner.Loading()
			banner.Type("Port Scanner", color.New(color.FgRed, color.Bold))
			time.Sleep(2 * time.Second)
			banner.Clear()
			var domain string
			color.New(color.FgHiWhite).Print("Enter domain name: ")
			fmt.Scanln(&domain)
			port.Scan(domain)
			return

		case "4":
			banner.Loading()
			banner.Type("Good Bye!", color.New(color.FgGreen, color.Bold))
			return // পুরো program exit

		default:
			banner.Loading()
			banner.Type("Invalid Input", color.New(color.FgRed, color.Bold))
		}
	}
}
