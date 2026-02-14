# Contributing to Go Interview Prep

Contributions are welcome! Here's how you can help:

## How to Contribute

1. **Fork** the repository
2. **Create a branch** for your feature: `git checkout -b feature/new-topic`
3. **Make your changes** and ensure they compile: `go build ./...`
4. **Run checks**: `go vet ./...`
5. **Submit a Pull Request**

## Guidelines

- Each topic should be a **self-contained** directory with its own `main.go`
- Include **interview Q&A** as comments in the code
- All code must pass `go build ./...` and `go vet ./...`
- Keep examples **runnable** -- users should be able to `go run ./topic_name/`
- Follow the existing naming convention: `XX_topic_name/main.go`

## Adding a New Topic

1. Create a new directory: `15_your_topic/main.go`
2. Follow the existing format with section headers and interview questions
3. Update `main.go` (root) to include your topic in the menu
4. Update `README.md` with the new topic in the table

## Reporting Issues

Found an error in an example? Open an issue with:
- Which topic file has the error
- What the expected behavior should be
- Your Go version (`go version`)

## Code of Conduct

Be respectful and constructive. We're all here to learn.
