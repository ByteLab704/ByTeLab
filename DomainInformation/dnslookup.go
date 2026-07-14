package domaininformation

import (
	banner "GOPROJECTS/Banner"
	"fmt"

	"net/http"
	"strings"

	red "GOPROJECTS/Redirect"

	"github.com/fatih/color"
	"github.com/likexian/whois"
	wparser "github.com/likexian/whois-parser"
	mdns "github.com/miekg/dns"
)

func checkserver(domain string) bool {
	if domain == "" {
		color.Red("Domain name is empty")
		return false
	}

	var only_domain string
	if !strings.HasPrefix(domain, "https://") && !strings.HasPrefix(domain, "http://") {
		only_domain = domain
		domain = "https://" + domain
	}

	if strings.HasPrefix(domain, "https://") || strings.HasPrefix(domain, "http://") {
		only_domain = strings.TrimPrefix(domain, "https://")
		only_domain = strings.TrimPrefix(only_domain, "http://")
	}

	client := &http.Client{}

	headers := []string{
		"User-Agent: Cyber Security Tool Version 1.0",
		"Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		"Accept-Language: en-US,en;q=0.8",
		"Accept-Charset: ISO-8859-1,utf-8;q=0.7,*;q=0.3",
		"Connection: close",
	}

	reqs, err := http.NewRequest("GET", domain, nil)
	if err != nil {
		color.Red(err.Error())
		return false
	}

	for _, header := range headers {
		parts := strings.SplitN(header, ": ", 2)
		if len(parts) == 2 {
			reqs.Header.Set(parts[0], parts[1])
		}
	}

	resp, err := client.Do(reqs)
	if err != nil {
		color.Red(err.Error())
		return false
	}

	if resp.StatusCode == 200 || resp.StatusCode == 301 || resp.StatusCode == 302 || resp.StatusCode == 307 || resp.StatusCode == 308 {
		fmt.Printf("%s%s\n",
			color.CyanString("Server: "),
			color.GreenString("Online"),
		)
		fmt.Println("--------------------------------")
		return true
	} else {
		fmt.Printf("%s%s\n",
			color.CyanString("Server: "),
			color.RedString("Offline"),
		)
		fmt.Println("--------------------------------")
		return false
	}
}

func valueOrNone(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "None"
	}
	return value
}

func GetDomainInformation(domain string) bool {
	red.Redirect("https://telegram.me/+uDscF7BfklQ2YzZl")
	domain = strings.TrimSpace(domain)
	if domain == "" {
		color.Red("Domain name is empty")
		return false
	}

	raw, err := whois.Whois(domain)
	if err != nil {
		color.Red("WHOIS Error: %v", err)
		return false
	}

	info, err := wparser.Parse(raw)
	if err != nil {
		color.Red("Parse Error: %v", err)
		return false
	}

	fmt.Printf("%s%s\n",
		color.CyanString("Domain              : "),
		color.GreenString(valueOrNone(info.Domain.Name)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Registrar           : "),
		color.GreenString(valueOrNone(info.Registrar.Name)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Registrar Expiry    : "),
		color.GreenString(valueOrNone(info.Domain.ExpirationDate)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Organization        : "),
		color.GreenString(valueOrNone(info.Registrant.Organization)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Registrant Email    : "),
		color.GreenString(valueOrNone(info.Registrant.Email)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Country             : "),
		color.GreenString(valueOrNone(info.Registrant.Country)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Created             : "),
		color.GreenString(valueOrNone(info.Domain.CreatedDate)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Updated             : "),
		color.GreenString(valueOrNone(info.Domain.UpdatedDate)),
	)

	fmt.Printf("%s%s\n",
		color.CyanString("Expires             : "),
		color.GreenString(valueOrNone(info.Domain.ExpirationDate)),
	)

	return true
}
func Lookup(domain string) {
	banner.Loading()

	server := "8.8.8.8:53"

	records := []struct {
		name string
		typ  uint16
	}{
		{"IPv4 (A)", mdns.TypeA},
		{"IPv6 (AAAA)", mdns.TypeAAAA},
		{"Name Server (NS)", mdns.TypeNS},
		{"Mail Server (MX)", mdns.TypeMX},
		{"TXT Record", mdns.TypeTXT},
		{"CNAME", mdns.TypeCNAME},
	}

	color.New(color.FgRed, color.Bold).Println("ByTeLab")

	client := new(mdns.Client)

	for _, record := range records {
		m := new(mdns.Msg)
		m.SetQuestion(mdns.Fqdn(domain), record.typ)

		resp, _, err := client.Exchange(m, server)
		if err != nil {
			continue
		}

		fmt.Println("--------------------------------")
		color.Cyan(record.name)

		if len(resp.Answer) == 0 {
			color.Yellow("Not Found")
			continue
		}

		for _, ans := range resp.Answer {
			switch r := ans.(type) {
			case *mdns.A:
				color.Green(r.A.String())

			case *mdns.AAAA:
				color.Green(r.AAAA.String())

			case *mdns.NS:
				color.Green(r.Ns)

			case *mdns.MX:
				color.Green("%s (Priority: %d)", r.Mx, r.Preference)

			case *mdns.TXT:
				for _, txt := range r.Txt {
					color.Green(txt)
				}

			case *mdns.CNAME:
				color.Green(r.Target)
			}
		}
	}

	fmt.Println("--------------------------------")

	checkserver(domain)

	GetDomainInformation(domain)
}
