# envguard

`envguard` checks deployment environment variables before an application starts.
It is a small, dependency-free Go CLI with deterministic, human-readable errors.

## Install

```sh
go install github.com/byyuchun/envguard/cmd/envguard@latest
```

## Usage

Check that required variables are set and non-empty:

```sh
envguard check DATABASE_URL API_TOKEN
```

Missing and empty variables produce separate messages, and the exit status is `1`.
Invalid command usage exits `2`; successful validation exits `0`. Duplicate names are
checked once and reported in sorted order.

Use a JSON contract when the set of variables belongs with the application:

```sh
envguard validate --config envguard.json
```

```json
{
  "variables": {
    "DATABASE_URL": {"required": true, "type": "url", "schemes": ["postgres", "postgresql"]},
    "API_TOKEN": {"required": true, "minLength": 16},
    "PORT": {"required": true, "type": "integer", "minimum": 1, "maximum": 65535},
    "ENVIRONMENT": {"required": true, "pattern": "^(dev|staging|prod)$"},
    "ENABLE_METRICS": {"type": "boolean"},
    "REQUEST_TIMEOUT": {"type": "duration", "minDuration": "1s", "maxDuration": "30s"},
    "BIND_ADDRESS": {"type": "ip"},
    "LOG_LEVEL": {"required": false, "enum": ["debug", "info", "warn", "error"]}
  }
}
```

Contract decoding rejects unknown fields, duplicate JSON object keys, trailing JSON,
empty names, and contracts without variables. Optional variables are ignored when unset or empty. The `integer`
type accepts base-10 signed 64-bit integers and rejects fractions, hexadecimal
values, surrounding whitespace, and overflow. Boolean values must be exactly
`true`, `false`, `1`, or `0`; variants such as `yes`, `on`, and `TRUE` are rejected.
Use `enum` alone for fixed string choices or together with `integer` for numeric
choices. Empty and duplicate enum entries are rejected when the contract is decoded.
`pattern` uses Go's RE2 regexp syntax and is unanchored by default; use `^` and `$`
for whole-string matching. Invalid expressions are contract errors, while a value
that does not match produces a validation violation. `minLength` and `maxLength`
are inclusive and count Unicode code points rather than bytes. Negative or
contradictory bounds are rejected as invalid contracts. Integer rules also accept
inclusive `minimum` and `maximum` bounds; ranges on non-integer types and reversed
ranges are contract errors. The `url` type requires an absolute URL with a host;
optional lowercase `schemes` restrict the protocol. Validation messages never
include the submitted URL, which may contain credentials. Duration values use Go
syntax (`30s`, `250ms`, `1m30s`) and may have inclusive `minDuration` and
`maxDuration` bounds. Bounds are parsed as part of the contract, so typos fail
before any value is checked. `ip` accepts IPv4 and IPv6 addresses, including IPv6
zones; `cidr` accepts IPv4 and IPv6 prefixes. A prefix may retain host bits, so
`192.168.1.25/24` is valid.

Use the package in tests or custom startup checks:

```go
violations := envguard.ValidateRequired(
    []string{"DATABASE_URL"},
    os.LookupEnv,
)
```

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/envguard
```

Every pull request runs formatting, vet, race-enabled tests, and a build in GitHub
Actions.
