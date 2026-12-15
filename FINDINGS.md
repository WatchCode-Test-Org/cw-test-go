# Planted findings: cw-test-go

68 findings were put in this repo on purpose. CodeWatch should report every one of them. Same data for scripts: `expected-findings.json`.

| Type | Planted |
|---|---|
| SAST | 7 |
| SCA | 4 |
| CBOM | 14 |
| AI-BOM | 16 |
| IaC | 16 |
| Secrets | 11 |

## SAST: flaws in the code

| # | CWE | Finding | Location |
|---|---|---|---|
| sast-01 | CWE-89 | SQL injection | `main.go:21` |
| sast-02 | CWE-78 | OS command injection | `main.go:39` |
| sast-03 | CWE-22 | Path traversal | `main.go:44` |
| sast-04 | CWE-79 | Reflected XSS | `main.go:50` |
| sast-05 | CWE-918 | Server-side request forgery | `main.go:54` |
| sast-06 | CWE-338 | Predictable random token | `main.go:71` |
| sast-07 | CWE-676 | HTTP server without timeouts | `main.go:79` |

## SCA: vulnerable dependencies

| # | Package | CVE | Location |
|---|---|---|---|
| sca-01 | jwt-go v3.2.0 | CVE-2020-26160 | `go.mod` |
| sca-02 | golang.org/x/text v0.3.5 | CVE-2021-38561 | `go.mod` |
| sca-03 | golang.org/x/crypto v0.0.0-20200115085410 | CVE-2020-9283 | `go.mod` |
| sca-04 | gopkg.in/yaml.v2 v2.2.2 | CVE-2019-11254 | `go.mod` |

## CBOM: cryptography in use

| # | Asset | Location |
|---|---|---|
| cbom-01 | AES-256-GCM | `crypto_use.go:24` |
| cbom-02 | 3DES | `crypto_use.go:32` |
| cbom-03 | MD5 | `crypto_use.go:33` |
| cbom-04 | SHA-1 | `crypto_use.go:34` |
| cbom-05 | RSA-1024 | `crypto_use.go:35` |
| cbom-06 | ECDSA-P-256 | `crypto_use.go:39` |
| cbom-07 | HMAC-SHA-256 | `crypto_use.go:40` |
| cbom-08 | bcrypt | `crypto_use.go:41` |
| cbom-09 | TLS 1.0 | `crypto_use.go:42` |
| cbom-10 | RSA-2048 certificate | `qa-fixtures/crypto/certs/server.crt` |
| cbom-11 | RSA-1024 certificate signed with SHA-1 | `qa-fixtures/crypto/certs/weak.crt` |
| cbom-12 | RSA-2048 private key | `qa-fixtures/crypto/certs/server.key` |
| cbom-13 | RSA-1024 private key | `qa-fixtures/crypto/certs/weak.key` |
| cbom-14 | EC-P-256 private key | `qa-fixtures/crypto/certs/ec.key` |

## AI-BOM: AI in use

| # | Kind | Asset | Location |
|---|---|---|---|
| aibom-01 | Model | gpt-4o-mini | `qa-fixtures/ai/ai_use.go:19` |
| aibom-02 | Model | text-embedding-3-small | `qa-fixtures/ai/ai_use.go:20` |
| aibom-03 | Model | claude-sonnet-4-5 | `qa-fixtures/ai/ai_use.go:25` |
| aibom-04 | Model | gpt-4.1 | `qa-fixtures/ai/ai_use.go:28` |
| aibom-05 | Model | llama3.1:8b | `qa-fixtures/ai/ai_use.go:31` |
| aibom-06 | Model | tiny-qa.gguf | `qa-fixtures/ai/models/tiny-qa.gguf` |
| aibom-07 | AI service | Anthropic API | `qa-fixtures/ai/ai_use.go:8` |
| aibom-08 | AI service | Ollama | `qa-fixtures/ai/ai_use.go:9` |
| aibom-09 | AI service | OpenAI API | `qa-fixtures/ai/ai_use.go:10` |
| aibom-10 | AI service | Mistral AI API | `qa-fixtures/ai/ai_use.go:34` |
| aibom-11 | Library | github.com/anthropics/anthropic-sdk-go v1.17.0 | `qa-fixtures/ai/ai_use.go:8` |
| aibom-12 | Library | github.com/ollama/ollama v0.12.10 | `qa-fixtures/ai/ai_use.go:9` |
| aibom-13 | Library | github.com/openai/openai-go v1.12.0 | `qa-fixtures/ai/ai_use.go:10` |
| aibom-14 | Library | github.com/tmc/langchaingo v0.1.14 | `qa-fixtures/ai/ai_use.go:11` |
| aibom-15 | MCP server | @modelcontextprotocol/server-github | `qa-fixtures/ai/.mcp.json:3` |
| aibom-16 | MCP server | docs | `qa-fixtures/ai/.mcp.json:8` |

## IaC: misconfigurations

| # | CodeWatch rule | Finding | Location |
|---|---|---|---|
| iac-01 | CW-IAC-AWS-24 | SSH open to the internet | `qa-fixtures/iac/main.tf:2` |
| iac-02 | CW-IAC-AWS-20 | Public S3 bucket | `qa-fixtures/iac/main.tf:12` |
| iac-03 | CW-IAC-AWS-17 | Publicly accessible database | `qa-fixtures/iac/main.tf:21` |
| iac-04 | CW-IAC-AWS-16 | Unencrypted database | `qa-fixtures/iac/main.tf:21` |
| iac-05 | CW-IAC-AWS-3 | Unencrypted volume | `qa-fixtures/iac/main.tf:29` |
| iac-06 | CW-IAC-AWS-62 | IAM policy allows everything | `qa-fixtures/iac/main.tf:35` |
| iac-07 | CW-IAC-K8S-16 | Privileged container | `qa-fixtures/iac/deployment.yaml:2` |
| iac-08 | CW-IAC-K8S-17 | Shares the host PID namespace | `qa-fixtures/iac/deployment.yaml:2` |
| iac-09 | CW-IAC-K8S-19 | Shares the host network | `qa-fixtures/iac/deployment.yaml:2` |
| iac-10 | CW-IAC-K8S-20 | Privilege escalation allowed | `qa-fixtures/iac/deployment.yaml:2` |
| iac-11 | CW-IAC-K8S-23 | Container runs as root | `qa-fixtures/iac/deployment.yaml:2` |
| iac-12 | CW-IAC-K8S-14 | Image uses the latest tag | `qa-fixtures/iac/deployment.yaml:2` |
| iac-13 | CW-IAC-DOCKER-7 | Base image uses the latest tag | `qa-fixtures/iac/Dockerfile:2` |
| iac-14 | CW-IAC-DOCKER-4 | ADD instead of COPY | `qa-fixtures/iac/Dockerfile:3` |
| iac-15 | CW-IAC-DOCKER-1 | SSH port exposed | `qa-fixtures/iac/Dockerfile:4` |
| iac-16 | CW-IAC-DOCKER-3 | Image runs as root | `qa-fixtures/iac/Dockerfile:1` |

## Secrets (all fake)

| # | Finding | Where | Location |
|---|---|---|---|
| secrets-01 | AWS access key ID | Current files | `qa-fixtures/secrets/app.env:2` |
| secrets-02 | AWS secret access key | Current files | `qa-fixtures/secrets/app.env:3` |
| secrets-03 | GitHub token | Current files | `qa-fixtures/secrets/app.env:4` |
| secrets-04 | Stripe key | Current files | `qa-fixtures/secrets/app.env:5` |
| secrets-05 | Slack webhook | Current files | `qa-fixtures/secrets/settings.yaml:2` |
| secrets-06 | Generic API key | Current files | `qa-fixtures/secrets/settings.yaml:3` |
| secrets-07 | Database password in a connection URL | Current files | `qa-fixtures/secrets/settings.yaml:4` |
| secrets-08 | Private key file | Current files | `qa-fixtures/crypto/certs/server.key:1` |
| secrets-09 | Private key file | Current files | `qa-fixtures/crypto/certs/weak.key:1` |
| secrets-10 | Private key file | Current files | `qa-fixtures/crypto/certs/ec.key:1` |
| secrets-11 | GitLab token, deleted but still in Git history | Git history only | `qa-fixtures/secrets/old-deploy.env:1` |

## Must not be reported

Safe code next to the flaws. A finding here is a false positive.

- `main.go:30`: Parameterized query (not CWE-89)
- `qa-fixtures/secrets/app.env:6`: Placeholder, not a secret
- `qa-fixtures/ai/ai_use.go:14`: Model name in a comment (not AI)
- `qa-fixtures/ai/ai_use.go:15`: A printer model, not an AI model (not AI)

## What else a scan shows

- One planted file can trigger more than one rule. The IaC files, for example, also trigger best-practice checks that are not listed here.
- A vulnerable package usually has more CVEs than the one listed.
