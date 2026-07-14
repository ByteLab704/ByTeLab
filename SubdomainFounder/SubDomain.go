package subdomainfounder

import (
	banner "GOPROJECTS/Banner"
	"bufio"
	"fmt"
	"time"

	// removed image/color import; using fmt for output
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/fatih/color"

	red "GOPROJECTS/Redirect"
)

func GetDomains() ([]string, error) {
	const wordlist = "WordList/subdomains.txt"

	urls := []string{
		"https://raw.githubusercontent.com/danielmiessler/SecLists/refs/heads/master/Discovery/DNS/subdomains-top1million-110000.txt",
		"https://raw.githubusercontent.com/danielmiessler/SecLists/refs/heads/master/Discovery/DNS/subdomains-spanish.txt",
		"https://raw.githubusercontent.com/danielmiessler/SecLists/refs/heads/master/Discovery/DNS/subdomains-top1million-20000.txt",
		"https://raw.githubusercontent.com/danielmiessler/SecLists/refs/heads/master/Discovery/DNS/subdomains-top1million-5000.txt",
		"https://raw.githubusercontent.com/danielmiessler/SecLists/refs/heads/master/Discovery/DNS/services-names.txt",
	}

	// File না থাকলে download করে merge করবে
	if _, err := os.Stat(wordlist); os.IsNotExist(err) {

		if err := os.MkdirAll("WordList", 0755); err != nil {
			return nil, err
		}

		out, err := os.Create(wordlist)
		if err != nil {
			return nil, err
		}
		defer out.Close()

		seen := make(map[string]bool)

		for _, url := range urls {
			resp, err := http.Get(url)
			if err != nil {
				return nil, err
			}

			scanner := bufio.NewScanner(resp.Body)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())

				if line == "" || seen[line] {
					continue
				}

				seen[line] = true
				fmt.Fprintln(out, line)
			}

			if err := scanner.Err(); err != nil {
				resp.Body.Close()
				return nil, err
			}

			resp.Body.Close()
		}
	}

	// Local file থেকে read করবে
	file, err := os.Open(wordlist)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var domains []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			domains = append(domains, line)
		}
	}

	return domains, scanner.Err()
}

func ScanSubs(domain string) {
	banner.Loading()

	subs, err := GetDomains()
	red.Redirect("https://telegram.me/+uDscF7BfklQ2YzZl")
	if err != nil {
		fmt.Println(err)
		return
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	const workers = 500

	jobs := make(chan string, workers)

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		results []string
	)

	// Workers
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for host := range jobs {

				// DNS Lookup

				url := "https://" + host

				resp, err := client.Get(url)
				if err != nil {
					continue
				}
				resp.Body.Close()

				switch resp.StatusCode {

				case 200, 301, 302, 303, 307, 308, 400, 401, 403, 405, 408, 520:

					mu.Lock()
					results = append(results, host)
					mu.Unlock()

					fmt.Printf(
						"%s ---> %-40s \n",
						color.GreenString(resp.Status),
						host,
					)

				default:

					fmt.Printf(
						"%s ---------------->  %-40s\n",
						color.HiBlackString(resp.Status),
						host,
					)
				}
			}
		}()
	}

	// Send Jobs
	for _, sub := range subs {

		sub = strings.TrimSpace(sub)
		if sub == "" {
			continue
		}

		jobs <- sub + "." + domain
	}

	close(jobs)
	wg.Wait()

	fmt.Println()
	color.Cyan("==============================")
	color.Green("Live Subdomains : %d", len(results))
	color.Cyan("==============================")

	// Save found subdomains to file
	if len(results) > 0 {
		data := strings.Join(results, "\n")
		if err := os.WriteFile("saved_subdomains.txt", []byte(data), 0644); err != nil {
			fmt.Println("Error saving results:", err)
		} else {
			fmt.Println("Saved results to saved_subdomains.txt")
		}
	} else {
		fmt.Println("No live subdomains found to save.")
	}
}
