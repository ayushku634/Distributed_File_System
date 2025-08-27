# Contributing to Distributed File System

First off, thanks for taking the time to contribute! 🎉

The following is a set of guidelines for contributing to the Distributed File System project. These are mostly guidelines, not rules. Use your best judgment, and feel free to propose changes to this document in a pull request.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
  - [Reporting Bugs](#reporting-bugs)
  - [Suggesting Enhancements](#suggesting-enhancements)
  - [Code Contributions](#code-contributions)
- [Development Setup](#development-setup)
- [Coding Standards](#coding-standards)
- [Commit Messages](#commit-messages)
- [Pull Request Process](#pull-request-process)

## Code of Conduct

This project and everyone participating in it is governed by our commitment to creating a welcoming and inclusive environment. By participating, you are expected to uphold this standard.

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check the existing issues to avoid duplicates. When you are creating a bug report, please include as many details as possible:

- **Use a clear and descriptive title**
- **Describe the exact steps to reproduce the problem**
- **Provide specific examples to demonstrate the steps**
- **Describe the behavior you observed after following the steps**
- **Explain which behavior you expected to see instead and why**
- **Include screenshots and animated GIFs if applicable**

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion, please include:

- **Use a clear and descriptive title**
- **Provide a step-by-step description of the suggested enhancement**
- **Provide specific examples to demonstrate the steps**
- **Describe the current behavior and explain which behavior you expected to see instead**
- **Explain why this enhancement would be useful**

### Code Contributions

#### Development Setup

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/yourusername/Distributed_File_System.git
   cd Distributed_File_System
   ```
3. Add the upstream repository:
   ```bash
   git remote add upstream https://github.com/ayushku634/Distributed_File_System.git
   ```
4. Install dependencies:
   ```bash
   go mod download
   ```
5. Create a branch for your changes:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Coding Standards

### Go Code Style

- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Use `go fmt` to format your code
- Use `go vet` to check for potential issues
- Write comprehensive tests for new functionality
- Document public functions and types with comments

### File Organization

- Keep related functionality together
- Use meaningful package and file names
- Separate concerns appropriately
- Follow the existing project structure

### Testing

- Write unit tests for all new functionality
- Ensure tests are deterministic and can run independently
- Use table-driven tests where appropriate
- Aim for good test coverage without obsessing over percentages

### Example Test Structure

```go
func TestNewFeature(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        {
            name:     "valid input",
            input:    "test",
            expected: "expected",
            wantErr:  false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := NewFeature(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("NewFeature() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if result != tt.expected {
                t.Errorf("NewFeature() = %v, expected %v", result, tt.expected)
            }
        })
    }
}
```

## Commit Messages

Write clear and meaningful commit messages:

- Use the present tense ("Add feature" not "Added feature")
- Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
- Limit the first line to 72 characters or less
- Reference issues and pull requests liberally after the first line

### Examples

```
Add TCP connection pooling for better performance

- Implement connection pool with configurable size
- Add metrics for pool utilization
- Update documentation for new configuration options

Fixes #123
```

## Pull Request Process

1. **Update tests**: Ensure all tests pass and add new tests for your changes
2. **Update documentation**: Update README.md or other docs if needed
3. **Check your code**: Run `go fmt`, `go vet`, and `make test`
4. **Create the PR**: Use a clear title and description
5. **Link issues**: Reference any related issues in the PR description

### PR Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Tests pass locally
- [ ] Added new tests for changes
- [ ] Manual testing completed

## Checklist
- [ ] Code follows project style guidelines
- [ ] Self-reviewed the code
- [ ] Commented hard-to-understand areas
- [ ] Updated documentation
- [ ] No new warnings introduced
```

## Architecture Decisions

When making significant architectural changes:

1. Open an issue to discuss the change first
2. Consider backward compatibility
3. Update architecture documentation
4. Provide migration guides if needed

## Getting Help

- Check existing issues and discussions
- Create an issue for questions
- Be patient and respectful in all communications

Thank you for contributing to making this project better! 🚀