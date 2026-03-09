# ✅ Go Todo CLI

A simple, production-style command-line task manager built with Go and [Cobra](https://github.com/spf13/cobra). Manage your daily todos right from the terminal — add, list, complete, and delete tasks with ease.

## Features

- **Add** tasks with a single command
- **List** all tasks with completion status
- **Mark tasks as done** with a checkmark indicator
- **Delete** tasks by ID
- **Persistent storage** — tasks are saved to a local JSON file

## Project Structure

```
go-todo-cli/
├── main.go                       # Application entry point
├── cmd/
│   └── root.go                   # Root command setup (Cobra)
├── internal/
│   ├── todo/
│   │   ├── model.go              # Todo data model
│   │   ├── repository.go         # Repository interface
│   │   └── service.go            # Business logic layer
│   └── storage/
│       └── json_store.go         # JSON file-based storage implementation
├── pkg/
│   └── cli/
│       └── commands.go           # CLI command definitions (add, list, done, delete)
├── data/
│   └── todos.json                # Persistent task storage
├── go.mod
└── go.sum
```

## Prerequisites

- [Go](https://go.dev/dl/) **1.24** or later

## Installation

### Clone & Build

```bash
git clone https://github.com/OFFICIALNITIN/go-todo-cli.git
cd go-todo-cli
go build -o todo .
```

This creates a `todo` binary in the current directory. You can move it to a directory on your `PATH` for global access:

```bash
# Linux / macOS
sudo mv todo /usr/local/bin/
```

### Or Run Directly

```bash
go run . <command>
```

## Usage

### Add a task

```bash
todo add "Buy groceries"
# Task added successfully
```

### List all tasks

```bash
todo list
# [ ] 1 Buy groceries
# [✓] 2 Read a book
```

### Mark a task as done

```bash
todo done 1
# Task marked as completed
```

### Delete a task

```bash
todo delete 1
# Task deleted successfully
```

## Architecture

The project follows a **clean architecture** pattern with clear separation of concerns:

| Layer | Package | Responsibility |
|-------|---------|----------------|
| **Entry** | `main`, `cmd` | Application bootstrap & root command |
| **Interface** | `pkg/cli` | CLI commands — user-facing input/output |
| **Business** | `internal/todo` | Domain model, service logic, repository contract |
| **Storage** | `internal/storage` | JSON file-based persistence |

The `Repository` interface in `internal/todo` decouples the business logic from the storage layer, making it easy to swap in a different backend (e.g., SQLite, PostgreSQL) without changing the service code.

## Built With

- [Go](https://go.dev/) — Programming language
- [Cobra](https://github.com/spf13/cobra) — CLI framework

## License

This project is open-source and available under the [MIT License](LICENSE).
