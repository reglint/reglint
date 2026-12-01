---
description: RegLint compared with Super-Linter, CodeQL and GitHub code scanning, golangci-lint, tfsec, and Semgrep — what each tool analyzes, where its rules come from, and when to run RegLint beside it.
---

# RegLint vs Other Linters and Code Scanning Tools

RegLint is a static code analysis linter whose rules you write in plain YAML: a message, an RE2 regex, and a severity. A single static binary scans any file type and reports findings as PR annotations, JSON, or SARIF for GitHub code scanning. This page compares it with the tools teams usually evaluate alongside it, so you can decide what to replace and what to stack.

| Tool | What it analyzes | Where the rules come from | Best for |
|---|---|---|---|
| **RegLint** | Any text file, with RE2 regex | Your own YAML rules | House rules that span languages: banned APIs, secrets, headers, TODO policies |
| [CodeQL](https://codeql.github.com/) | Supported languages, with semantic data-flow analysis | GitHub's security queries | Security vulnerabilities in application code |
| [Super-Linter](https://github.com/super-linter/super-linter) | Many existing linters bundled together, one per language | Each bundled linter's configuration | Standard code quality checks in a polyglot repository |
| [golangci-lint](https://github.com/golangci/golangci-lint) | Go, running many Go linters | The Go linter ecosystem | Go idioms and bugs |
| [tfsec](https://github.com/aquasecurity/tfsec) | Terraform misconfigurations | Built-in checks | Infrastructure-as-code security |
| [Semgrep](https://semgrep.dev/) | Per-language pattern matching | Community rules and your own | Language-aware custom rules |

## RegLint vs Super-Linter

Super-Linter is a collection of existing linters packaged to run as one GitHub Action. It answers "does this code pass the standard code quality linters for its language?" RegLint answers "does this repository follow the rules only our team cares about?" in a single YAML file that applies to every file type.

| | Super-Linter | RegLint |
|---|---|---|
| Checks it runs | Many bundled linters | Only the rules you write |
| Writing a new rule | Add and configure another linter | Three lines of YAML |
| Configuration | Per-linter, many formats | One YAML schema |
| Runtime | Docker image with every linter installed | Single static binary, no runtime |
| Code scanning (SARIF) | Separate upload step | Native (`--format sarif`) |

**Bottom line**: keep Super-Linter for standard linters; add RegLint when you need a rule no linter ships, such as a banned API or a license header.

## RegLint vs CodeQL (GitHub code scanning)

CodeQL is GitHub's code analysis engine. It builds a database of a supported language's code and runs semantic queries that follow data flow, which is how it finds injection and other taint-style vulnerabilities; the results appear as code scanning alerts. RegLint matches text with regexes, knows nothing about language semantics, and uploads its own SARIF to the same alert view.

| | CodeQL | RegLint |
|---|---|---|
| Analysis type | Semantic, data-flow | Text pattern (RE2 regex) |
| Languages | Supported languages only | Any text file |
| Rules | GitHub's query suites, or QL you write | YAML you write |
| Finds | Known vulnerability classes | Patterns you define: secrets, banned APIs, insecure defaults |
| Cost | Free on public repositories; GitHub Code Security license for private ones | Free, MIT |
| Results | Code scanning alerts | Code scanning alerts (SARIF upload) and PR annotations |

**Bottom line**: these are complements. CodeQL for the vulnerability classes it knows; RegLint for the policies only your team can define. The [SARIF recipe](ci.md#sarif-recipe-github-actions) uploads RegLint results next to CodeQL's.

## RegLint vs golangci-lint

golangci-lint is a fast runner for Go linters such as govet, staticcheck, and errcheck, and it runs in GitHub Actions through `golangci/golangci-lint-action`. It has no equivalent outside Go. RegLint has no built-in Go knowledge, but the same `reglint-rules.yaml` can enforce a convention in Go files, Terraform, Markdown, and YAML workflows at once.

**Bottom line**: never a replacement. Run golangci-lint for Go correctness, RegLint for cross-cutting conventions that happen to include Go files.

## RegLint vs tfsec (Trivy)

tfsec checked Terraform against a built-in catalog of misconfigurations; it is now part of [Trivy](https://github.com/aquasecurity/trivy), which widened the scope to containers, Kubernetes, and cloud resources. RegLint can enforce a Terraform convention by pattern, for example rejecting `cidr_blocks = ["0.0.0.0/0"]`, but it does not understand providers or module graphs.

**Bottom line**: use Trivy for infrastructure misconfiguration; use RegLint for the naming or tagging conventions your cloud team agreed on.

## RegLint vs Semgrep

Semgrep matches code with per-language patterns that respect syntax; RegLint matches text with RE2 regexes. Semgrep is the better choice when a rule needs to know what a function call or an import is. RegLint is the better choice when the rule is a line-level pattern and you want one schema for Go, TypeScript, Terraform, shell, and config files.

## Is RegLint a SAST tool?

Partly. SAST (static application security testing) describes tools that analyze source code for security weaknesses without running it, and most SAST tools do data-flow analysis to find vulnerabilities like injection or XSS. RegLint is static analysis in the pipeline sense, and it catches what a regex can see: hardcoded secrets, banned hash functions, `http://` URLs, debug flags, and insecure defaults. It does not track data flow between functions, so it will not find a vulnerability whose danger depends on where input travels.

For security scanning in GitHub Actions, pair it with a SAST tool rather than substituting for one: CodeQL or Semgrep for vulnerability classes, RegLint for the policies you define.

## Which tools should run together?

- **A polyglot application repository**: CodeQL for security, golangci-lint (or the language's own linter) for correctness, RegLint for house rules.
- **An infrastructure repository**: Trivy for misconfigurations, RegLint for naming, tagging, and module conventions.
- **A monorepo with strict conventions**: Super-Linter for the standard checks, RegLint as the single place where team-specific rules live.

Give each tool its own SARIF `category` when uploading, so their alerts sit side by side under Code scanning alerts in the repository's Security tab. Code scanning itself is switched on in the [security and analysis settings](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-security-and-analysis-settings-for-your-repository), the "Code security and analysis" section of the repository's Settings.
