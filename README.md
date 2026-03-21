# 📧 Email Domain Security Checker (Go)

A command-line tool built with **Golang** to analyze email domain security by checking **MX, SPF, and DMARC records**.

This tool helps identify whether a domain is properly configured for secure email communication.

---

## 🚀 Features

* 📬 Detects **MX (Mail Exchange) records**
* 🛡️ Validates **SPF (Sender Policy Framework)**
* 🔐 Checks **DMARC (Domain-based Authentication)**
* ⚡ Fast and lightweight CLI tool
* 🧩 Built using Go standard libraries (`net`, `bufio`, etc.)

---

## 🏗️ How It Works

The tool reads domain names from input and performs:

* `net.LookupMX()` → checks mail servers
* `net.LookupTXT()` → extracts SPF records
* `net.LookupTXT("_dmarc."+domain)` → validates DMARC

---

## 📦 Project Structure

```bash
.
├── main.go        # Entry point & logic
├── go.mod
├── go.sum
```

---

## ⚙️ Setup & Run

### 1️⃣ Clone the repository

```bash
git clone https://github.com/your-username/email-domain-checker.git
cd email-domain-checker
```

---

### 2️⃣ Run the program

```bash
go run main.go
```

---

## 🧪 Usage

Enter domain names (one per line):

```bash
google.com
yahoo.com
example.com
```

---

## 📊 Output Format

```bash
domain, hasMX, hasSPF, SPF_record, hasDMARC, DMARC_record
```

### Example:

```bash
google.com, true, true, v=spf1 include:_spf.google.com ~all, true, v=DMARC1; p=reject
```

---

## 🧠 Concepts Used

* DNS lookup using Go (`net` package)
* String parsing & filtering
* CLI input handling (`bufio.Scanner`)

---

## 🔐 Why This Matters

Proper email authentication prevents:

* ✉️ Email spoofing
* 🚫 Spam & phishing attacks
* 🔓 Unauthorized email usage

---

## 🌱 Future Improvements

* 📄 Export results to CSV/JSON
* 🌐 Add web interface
* ⚡ Parallel domain processing
* 📊 Visualization dashboard

---

## 👨‍💻 Author

**Ujjwal Singh**
Backend Developer (Go)

---

## ⭐ Support

If you found this useful, consider giving it a ⭐ on GitHub!
