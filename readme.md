# ByTeLab

A fast and lightweight network reconnaissance toolkit written in **Go**.

ByTeLab is designed to provide useful domain and network information through a simple command-line interface. It is intended for learning, system administration, and security assessment of systems that you own or have permission to test.

---

## Features

* 🌐 Domain Information

  * IPv4 (A)
  * IPv6 (AAAA)
  * Name Servers (NS)
  * Mail Servers (MX)
  * TXT Records
  * CNAME Records
  * WHOIS Information
  * Server Status

* 🔍 Subdomain Finder

* 🚪 TCP Port Scanner

  * Fast worker pool implementation
  * Concurrent scanning
  * Open port detection

---

## Screenshot

```
██████╗ ██╗   ██╗████████╗███████╗██╗      █████╗ ██████╗
██╔══██╗╚██╗ ██╔╝╚══██╔══╝██╔════╝██║     ██╔══██╗██╔══██╗
██████╔╝ ╚████╔╝    ██║   █████╗  ██║     ███████║██████╔╝
██╔══██╗  ╚██╔╝     ██║   ██╔══╝  ██║     ██╔══██║██╔══██╗
██████╔╝   ██║      ██║   ███████╗███████╗██║  ██║██████╔╝
╚═════╝    ╚═╝      ╚═╝   ╚══════╝╚══════╝╚═╝  ╚═╝╚═════╝

                     ByTeLab Security Toolkit
```

---

## Installation

Clone the repository:

```bash
git clone https://github.com/ByteLab704/ByTeLab.git
```

Go to the project directory:

```bash
cd ByTeLab
```

Install dependencies:

```bash
go mod tidy
```

Run:

```bash
go run .
```

Or build the executable:

```bash
go build
```

---

## Usage

```
1. Domain Information
2. Subdomain Finder
3. Port Scanner
4. Exit
```

---

## Requirements

* Go 1.22 or newer
* Internet connection

---

## Roadmap

* [ ] SSL Certificate Information
* [ ] Reverse DNS Lookup
* [ ] HTTP Header Analysis
* [ ] DNSSEC Detection
* [ ] ASN Lookup
* [ ] CDN Detection
* [ ] JSON Export
* [ ] IPv6 Port Scanning

---

## Contributing

Contributions, feature requests, and bug reports are welcome.

If you'd like to contribute:

1. Fork the repository.
2. Create a new branch.
3. Commit your changes.
4. Open a Pull Request.

---

## Disclaimer

This project is intended for educational purposes and for use on systems and networks that you own or are explicitly authorized to assess. Always obtain permission before scanning or testing third-party systems.

---

## Author

**ByteLab**

GitHub: https://github.com/ByteLab704

Telegram: https://t.me/+uDscF7BfklQ2YzZl

YouTube: https://www.youtube.com/@ByteLab-ai-1

---

## License

This project is licensed under the MIT License.
