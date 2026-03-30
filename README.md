# Simple-RDBMS & Micro-payment Ledger

This project is an entry for the **Pesapal Junior Dev Challenge '26**. It features a custom-built Relational Database Management System (RDBMS) implemented from scratch in Go, demonstrated through a micro-payment ledger application.

## High-Level Architecture

The system is designed with a layered architecture, mimicking real-world database systems like SQLite and PostgreSQL:

1.  **Storage Layer**: Handles page alignment, file I/O, and buffer management (LRU).
2.  **Indexing Layer**: Implements a persistent B+ Tree for $O(\log n)$ data access.
3.  **SQL Engine**: A hand-written lexer and recursive descent parser that turns SQL strings into execution plans.
4.  **Web Layer**: A Go backend and modern CSS frontend for the ledger demonstration.

## Features

- **Binary Persistence**: Data is stored in a structured `.db` file, not JSON or CSV.
- **Slotted Pages**: Supports variable-length records and manages internal fragmentation.
- **B+ Tree Indexing**: Efficient primary and unique key lookups with node splitting.
- **SQL-like Interface**: Support for `CREATE`, `INSERT`, `SELECT`, and `JOIN`.
- **Interactive REPL**: A CLI for direct database administration.

## Installation & Running

### 1. Prerequisites
- Go 1.20+ installed.

### 2. Run the CLI (REPL)
```bash
go run cmd/db-cli/main.go
```
Example commands:
- `INSERT INTO users VALUES (1, 'Alice', 500)`
- `SELECT * FROM users WHERE id = 1`

### 3. Run the Web App
```bash
go run cmd/web/main.go
```
Visit `http://localhost:8080` to see the Micro-payment dashboard.

## Testing
Run the comprehensive test suite:
```bash
go test ./...
```

## Attribution
This project was built for educational and challenge purposes. Key architectural concepts were inspired by:
- Edward Sciore's *"Database Design and Implementation"* (SimpleDB concept).
- CMU's *15-445/645 - Database Systems* (BusTub/SamehadaDB inspiration).
- *Let's Build a Simple Database* (cstack's tutorial).
