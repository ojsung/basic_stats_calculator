# basic_stats_calculator

A calculator with some basic statistics functions. Very basic. Written in Go so I can get some practice in with the language.
Trying to keep the structure as clean as possible. Trying to keep it as TDD and tested as possible.

## Getting Started

### Running the tests

- Clone this repository
- Install `go` for your system
- Run `go test ./...`

### Running the web server

- Run `go run ./cmd/stats_server/` (or `make run`)
- Opens on `http://localhost:8080` by default
- Set the `PORT` environment variable to use a different port

### Running with Docker

- Run `docker compose up --build`
- Opens on `http://localhost:8080`

| Route | What it does |
|---|---|
| `/` | Binomial probability — P(X = k) |
| `/cdf` | Cumulative distribution — P(X ≤ k), with per-term breakdown |
| `/pvalue` | Binomial p-value — left-tail, right-tail, or two-tail |

## Roadmap

### Released

**V1** — Binomial probability calculator with HTTP/HTML web server

**V2** — Cumulative distribution and p-value calculators (left/right/two-tail)

### V3 Break out packages

- [x] Break out big_utils to own package (`pkg/bigutils`)
- [x] Break out matrix + operand into own package ([github.com/ojsung/matrix](https://github.com/ojsung/matrix))
- [x] Cumulative distribution computes each term from the previous one (n = 10,000: ~18s → ~7ms)
- [x] Right-tail p-values are summed directly, so tiny tails are accurate instead of negative
- [x] `IntPow` keeps 256-bit precision regardless of the input's precision

### V3.2 Correct arbitrary-precision math (`pkg/bigmath`)

- [x] `Exp`, `Ln`, `FloatPow`, `IntPow` and `Euler` are within 1 ulp at caller-chosen precision (`math/big` style)
- [x] No caches: results no longer depend on earlier calls, and the functions are safe for concurrent use
- [x] Domain errors (e.g. `Ln(0)`, `FloatPow(0, -1)`) return an error instead of panicking or returning a wrong value
- [x] Removed the Padé approximant and the dependency on `github.com/ojsung/matrix`

> **Note:** don't pass infinite exponents to `FloatPow`. It returns an error for an infinite `y`, even in cases like `2^+Inf` where the limit is well defined.

### V3.3 Binomial probability at any size

- [x] P(X = k) is computed in log space with Stirling's series (`bigmath.LnFactorial`), so it takes the same time for any n (n = 5,000,000: ~1 min → instant)
- [x] Cumulative and p-value calculations are limited to 1,000,000 terms (about half a second)
- [x] Summing far-tail terms is linear again (1,000,000 terms: ~34 s → ~0.5 s)
- [x] The web CDF page shows its per-term table for up to 10,000 rows

### V3.4 Hardening

- [x] Right-tail p-values sum only the right tail
- [x] A missing (nil) p returns an error instead of panicking
- [x] The web server caps request bodies at 4 KB, times out calculations after 10 s, and sets read, write and idle timeouts
- [x] Unknown URLs return 404 instead of the home page
- [x] Docker image and compose file
- [x] The command-line entrypoint's test checks its output

### V4

- [ ] Add linear and exponential (power) regression calculator

## Current Tasks

None. V3 is complete. I will pick this back up for V4 if I ever feel like it.
