package portscanner

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	rd "GOPROJECTS/Redirect"

	"github.com/fatih/color"
)

const workers = 500

func worker(ip string, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for port := range jobs {
		address := fmt.Sprintf("%s:%d", ip, port)

		conn, err := net.DialTimeout("tcp4", address, 2*time.Second)
		if err != nil {
			continue
		}

		conn.Close()
		results <- port
	}
}

func Scan(host string) {
	rd.Redirect("https://telegram.me/+uDscF7BfklQ2YzZl")
	color.New(color.FgRed, color.Bold).Println("ByTeLab")
	fmt.Println("------------------------------------------------")

	ips, err := net.LookupIP(host)
	if err != nil {
		color.Red("DNS Lookup Failed: %v", err)
		return
	}

	var ipv4 string
	for _, ip := range ips {
		if ip.To4() != nil {
			ipv4 = ip.String()
			break
		}
	}

	if ipv4 == "" {
		color.Red("No IPv4 address found.")
		return
	}

	color.Cyan("Target : %s", host)
	color.Cyan("IPv4   : %s", ipv4)
	color.Yellow("Scanning ports (1-65535)...")
	fmt.Println("------------------------------------------------")

	jobs := make(chan int, workers)
	results := make(chan int, 1024)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(ipv4, jobs, results, &wg)
	}

	go func() {
		for port := 1; port <= 65535; port++ {
			jobs <- port
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	openPorts := make([]int, 0)

	for port := range results {
		openPorts = append(openPorts, port)
	}

	sort.Ints(openPorts)

	color.Green("Open Ports")
	fmt.Println("------------------------------------------------")

	if len(openPorts) == 0 {
		color.Red("No open ports found.")
	} else {
		for _, port := range openPorts {
			color.Green("[OPEN] %d", port)
		}
	}

	fmt.Println("------------------------------------------------")
	color.Cyan("Total Open Ports : %d", len(openPorts))
	color.Green("Scan Finished!")
}
