# Spring Create

A fast, interactive CLI tool to generate Spring Boot backend projects directly from your terminal using [Spring Initializr](https://start.spring.io), inspired by `create-next-app`.

## Features

- **Interactive Wizard**: Guided terminal prompts for project identity, build tool, Java/Spring Boot versions, and dependencies.
- **Quick Mode & Flags**: Generate projects in one command without prompts using `--quick` and CLI flags.
- **Dynamic Initializr Metadata**: Always up-to-date Spring Boot versions, Java versions, and dependencies fetched directly from `start.spring.io`.
- **Dependency Discovery**: Browse and filter available dependencies right from the terminal with `spring-create list-deps`.
- **Persistent User Defaults**: Save preferred group ID, build tool, Java version, and dependencies in `~/.spring-create/config.yaml`.
- **Safe Archive Extraction**: Built-in ZIP Slip, symlink, size-limit, and existing-directory overwrite protection.

## Technology Stack

- **Go** — Core language
- **Cobra** — CLI commands and flag parsing
- **Huh** — Interactive terminal forms and multi-select prompts
- **Lipgloss** — Terminal styling
- **yaml.v3** — Configuration persistence
- **net/http, encoding/json, archive/zip, httptest** — Standard library networking, JSON, archive handling, and testing

## Installation

### Using `go install`

```bash
go install github.com/krisharma955/spring-create@latest
```

Ensure your Go binary directory (`$(go env GOPATH)/bin`) is in your `PATH`.

### From Source

```bash
git clone https://github.com/krisharma955/spring-create.git
cd spring-create
make build
```

### Prebuilt Binaries

Download binaries and SHA256 checksums for macOS (Apple Silicon & Intel), Linux, and Windows from the [GitHub Releases](https://github.com/krisharma955/spring-create/releases) page.

## Usage

### Interactive Mode

Launch the interactive wizard:

```bash
spring-create
```

Or pre-fill the project name:

```bash
spring-create subnet
```

### Quick Mode

Skip interactive prompts and use flags + defaults:

```bash
spring-create subnet --quick
```

```bash
spring-create subnet --quick \
  --group com.krish \
  --build maven \
  --java 21 \
  --deps web,data-jpa,postgresql,validation,lombok
```

## Available CLI Flags

| Flag | Description |
|---|---|
| `--name` | Project name |
| `--group` | Group ID (e.g., `com.example`) |
| `--artifact` | Artifact ID |
| `--package` | Base Java package name |
| `--build` | Build tool (`maven`, `gradle`, `gradle-kotlin`) |
| `--language` | Programming language (`java`, `kotlin`, `groovy`) |
| `--java` | Java version (e.g., `21`, `17`) |
| `--boot` | Spring Boot version |
| `--config-format` | Spring configuration file format (`properties`, `yaml`) |
| `--deps` | Comma-separated dependency IDs |
| `--dir` | Output directory |
| `--quick` | Skip interactive prompts and use flags/defaults |
| `--force` | Allow overwriting an existing non-empty directory |

### Other Commands

```bash
spring-create list-deps                  # List all available dependencies
spring-create list-deps --filter jpa     # Filter dependencies
spring-create config                     # View saved configuration
spring-create config init                # Create default ~/.spring-create/config.yaml
spring-create config set --group com.me  # Update saved defaults
spring-create config reset               # Remove saved configuration
spring-create version                    # Print version info
```

## Dependency Selection

In interactive mode, dependencies are loaded dynamically from Spring Initializr and displayed in a searchable multi-select list (press `/` to filter, `Space` to toggle, `Enter` to confirm).

In quick mode, pass comma-separated dependency IDs via `--deps`:

```bash
spring-create my-api --quick --deps web,data-jpa,postgresql,lombok
```

## Configuration

User preferences are stored in `~/.spring-create/config.yaml`:

```yaml
defaults:
  build: maven
  language: java
  java: "21"
  group: com.krish
  config-format: yaml

dependencies:
  - web
  - data-jpa
  - postgresql
  - validation
  - lombok
```

CLI flags always override saved defaults, and missing config files do not block execution.

## Examples

```bash
# Interactive project creation
spring-create

# Quick Maven + Java 21 API
spring-create orders-api --quick --build maven --java 21 --deps web,data-jpa,postgresql

# Quick Gradle project in a custom directory
spring-create billing --quick --build gradle --dir ./services/billing --deps web,actuator

# Quick project with YAML configuration
spring-create my-api --quick --config-format yaml
```

## Development Setup

```bash
git clone https://github.com/krisharma955/spring-create.git
cd spring-create
go mod download
make build
```

Cross-compile for all supported platforms:

```bash
make build-all
```

## Testing

Run static analysis and the full unit + integration test suite:

```bash
make vet
make test
```

## Contributing

1. Fork the repository.
2. Create a feature branch (`git checkout -b feat/my-feature`).
3. Commit your changes with clear messages.
4. Ensure `go vet ./...` and `go test ./...` pass.
5. Open a Pull Request.

## License

MIT — see [LICENSE](LICENSE) for details.
