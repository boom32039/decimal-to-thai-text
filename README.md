# decimal-to-thai-text

A Go library that converts decimal numbers into Thai baht/satang text.

**Example:**
```
33333.75  →  สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์
1000000   →  หนึ่งล้านบาทถ้วน
0.21      →  ศูนย์บาทยี่สิบเอ็ดสตางค์
```

## Thai language rules applied

| Rule | Example |
|------|---------|
| Tens digit 1 omits "หนึ่ง" | 10 → "สิบ" not "หนึ่งสิบ" |
| Tens digit 2 becomes "ยี่" | 20 → "ยี่สิบ" not "สองสิบ" |
| Ones digit 1 in multi-digit number becomes "เอ็ด" | 21 → "ยี่สิบเอ็ด" |
| Whole number with no satang appends "ถ้วน" | 1 → "หนึ่งบาทถ้วน" |
| Numbers ≥ 1,000,000 group by "ล้าน" recursively | 1,000,000 → "หนึ่งล้านบาทถ้วน" |

## Project structure

```
decimal-to-thai-text/
├── converter/
│   └── thai.go     # Core conversion logic (ToThaiText, intToThai, convertBelowMillion)
├── main.go         # Demo runner with test cases
├── go.mod
└── go.sum
```

## Prerequisites

| Tool | Minimum version | Install |
|------|----------------|---------|
| Go   | 1.21           | https://go.dev/dl/ |

> The `go.mod` references `go 1.26.3` which is a future toolchain directive. Any Go 1.21+ release will compile the code correctly.

## Getting started on a fresh machine

### 1. Install Go

```bash
# macOS (Homebrew)
brew install go

# Or download directly from https://go.dev/dl/ and follow the installer
```

Verify the installation:

```bash
go version
```

### 2. Clone the repository

```bash
git clone <repository-url>
cd decimal-to-thai-text
```

### 3. Install dependencies

```bash
go mod download
```

This fetches `github.com/shopspring/decimal`, the only external dependency.

### 4. Run the demo

```bash
go run main.go
```

Expected output (excerpt):

```
0
ศูนย์บาทถ้วน
========================
1
หนึ่งบาทถ้วน
========================
33333.75
สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์
========================
```

