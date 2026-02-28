# 🚀 letmecode - Universal Code Generator

A blazing fast, language-agnostic CLI tool built in Go. Generate Clean Architecture boilerplate, SQL migrations, and Markdown documentation directly from simple YAML schemas!

## 🔥 Features
* **Language & Stack Agnostic:** Powered by Go's robust `text/template` engine. If you can write a template, `letmecode` can generate it.
* **Smart Type Mapping:** Dynamically translates your abstract schema types (e.g., `string`, `time.Time`) into database-specific or language-specific types.
* **Zero Dependencies:** Ships as a single, lightweight compiled binary.
* **Built-in Commands:**
  * `letmecode init` - Scaffolds a starter `schema.yaml` instantly.
  * `letmecode generate` - Compiles your schema against any template with dynamic file naming.

## 🛠️ Included Template Examples
1. `templates/clean_arch/repo.go.tmpl` - Generates a Go Repository interface and struct.
2. `templates/migrations/init.sql.tmpl` - Generates intelligent SQL table definitions.
3. `templates/docs/markdown.md.tmpl` - Auto-generates Markdown data dictionaries.

## 🚦 Quick Start

1. **Initialize a new schema:**
   ```bash
   ./letmecode init
(This creates a schema.yaml file in your current directory)

Generate Go Repository:

Bash
./letmecode generate -f schema.yaml -t templates/clean_arch/repo.go.tmpl -o ./generated
Generate SQL Migration:

Bash
./letmecode generate -f schema.yaml -t templates/migrations/init.sql.tmpl -o ./generated
