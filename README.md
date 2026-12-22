# cocotola-1.26

[![Test](https://img.shields.io/github/actions/workflow/status/mocoarow/cocotola-1.26/test-push.yml?branch=main&event=push&logo=github&label=test)](https://github.com/mocoarow/cocotola-1.26/actions/workflows/test-push.yml)
[![E2E](https://img.shields.io/github/actions/workflow/status/mocoarow/cocotola-1.26/e2e.yml?branch=main&event=push&logo=github&label=e2e)](https://github.com/mocoarow/cocotola-1.26/actions/workflows/e2e.yml)
[![Codecov](https://img.shields.io/codecov/c/github/mocoarow/cocotola-1.26?logo=codecov)](https://codecov.io/gh/mocoarow/cocotola-1.26)
[![Release](https://img.shields.io/github/v/release/mocoarow/cocotola-1.26?logo=github)](https://github.com/mocoarow/cocotola-1.26/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mocoarow/cocotola-1.26?logo=go)](go.mod)
[![License](https://img.shields.io/github/license/mocoarow/cocotola-1.26)](LICENSE)

## Development Setup

### Conventional Commits

This project enforces [Conventional Commits](https://www.conventionalcommits.org/) format for commit messages.

#### Setup pre-commit hooks

1. Install pre-commit:

   ```bash
   pip install pre-commit
   ```

2. Install the git hooks:

   ```bash
   pre-commit install --hook-type commit-msg
   ```

3. (Optional) Run against all files to test:

   ```bash
   pre-commit run --all-files
   ```

#### Commit message format

Commit messages must follow this format:

```text
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `perf`: Performance improvements
- `test`: Adding or updating tests
- `build`: Build system changes
- `ci`: CI/CD changes
- `chore`: Other changes that don't modify src or test files
- `revert`: Revert a previous commit

**Examples:**

```bash
git commit -m "feat: add user authentication"
git commit -m "fix: resolve login redirect issue"
git commit -m "docs: update README with setup instructions"
```
