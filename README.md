# 🚀 EchoTrace
> **A lightning-fast network scanner built with Go.**

![Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

## 📖 About the Project

**EchoTrace** is a security tool designed to map networks and find open "doors" (ports) on servers. 

While traditional tools can be slow, checking one door at a time, **EchoTrace** uses the power of the **Go language** to check hundreds of doors simultaneously. It demonstrates how to build high-performance software that is both fast and efficient.

---

## 🎯 Why this project matters? (For Recruiters)

This project is not just a scanner; it is a demonstration of **modern software engineering skills**:

* **⚡ Concurrency (Multitasking):**
    * *The Concept:* Imagine a delivery driver delivering 1,000 packages one by one. It takes forever.
    * *My Solution:* EchoTrace hires 1,000 drivers to deliver all packages at the exact same time.
    * *The Tech:* It uses **Goroutines** to handle thousands of tasks in parallel without crashing the computer.

* **🛡️ Cybersecurity Awareness:**
    * Built with a "Security First" mindset, understanding how network reconnaissance works—a crucial skill for protecting systems.

* **🏗️ Clean Architecture:**
    * The code is organized professionally, separating the "logic" from the "interface," following industry standards.

---

## ⚡ Key Features

- **Blazing Fast:** Scans common ports in less than 2 seconds.
- **Smart Resource Management:** Uses computer memory efficiently.
- **Cross-Platform:** Runs on macOS, Linux, and Windows.
- **No Dependencies:** It's a standalone binary file—download and run.

---

## 🛠️ How to Run

If you want to test it yourself, follow these steps:

### 1. Requirements
You need [Go](https://go.dev/dl/) installed.

### 2. Installation

# Clone this repository
```bash
git clone [https://github.com/thbraum/echotracer.git](https://github.com/thbraum/echotracer.git)
```

# Enter the folder
```bash
cd echotracer
```

# Build the tool
```bash
go build -o echotrace cmd/echotrace/main.go
```

### 3. Usage

# Run the scanner
```bash
./echotrace
```

---

## ⚖️ Legal Disclaimer

**This tool is for educational purposes only.**
It was created to study network programming and security. Using this tool against servers you do not own or do not have permission to test is illegal. **Always act ethically.**

---

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
---
**Developed by [Matheus Braum](https://github.com/thbraum)**