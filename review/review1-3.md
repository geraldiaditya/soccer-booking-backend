# Review — Issues #1, #2, #3 (Bootstrap, `pkg/`, `internal/shared/`)

**Reviewer:** Claude Code · **Date:** 2026-05-31
**Scope:** Issues 1–3 of the microservices → modular-monolith refactor.

## Verdict

🟢 **Largely passing.** The build is clean and the structure faithfully follows
`issues/README.md`. There is **one design concern worth a decision** (the `Authenticate`
middleware requires the HMAC `X-Api-Key` on every JWT route, which contradicts the
"drop HMAC for internal calls" plan), plus a handful of minor polish/security items.

```
$ go build ./...   # rc=0
$ go vet ./...     # rc=0
```

Acceptance criteria status:
- #1 `go build ./...` ✅, skeleton matches ✅, `.gitignore` ✅, `.env.example` ⚠️ (one key missing)
- #2 `go build ./pkg/...` ✅, single Postgres pool + single Redis client ✅, response envelope + pagination ✅
- #3 `go build ./internal/shared/... ./config/...` ✅, config fails fast on missing keys ✅, middlewares reusable ✅

---

## 🟠 Major — worth a decision before moving on

### M1 — `Authenticate()` requires *both* a JWT *and* the HMAC `X-Api-Key`  *(Issue #3)*
`middlewares.go:218-238` runs `validateBearerToken` **and then** `validateAPIKey`:

```go
err = validateBearerToken(c, token) // JWT + redis session check
...
err = validateAPIKey(c)             // SHA256(serviceName:signatureKey:requestAt) == X-Api-Key
```

Per `issues/README.md`: *"The HMAC `X-Api-Key` signing used for service-to-service auth
is **dropped** for internal calls (kept only if any external caller still requires it)."*
As written, **every** authenticated endpoint now also demands `x-service-name`,
`x-apikey`, and `x-request-at` headers. Normal API clients (web/mobile) won't send
those, so all authenticated routes will return 401.

**Recommendation:** split the concerns — `Authenticate()` should validate the JWT only;
keep the HMAC check in a separate middleware (`AuthenticateWithoutToken()` already exists
for that) and apply it only to the routes that genuinely need service-to-service signing.
Please confirm the intended behavior.

---

## Issue #1 — Bootstrap module & skeleton

Solid. Directory tree matches the target layout, `.gitignore` covers
binaries/`.env`/`bin/`/`.idea/`/`tmp/`, `main.go` is the expected placeholder, build is green.

| Sev | Finding |
|-----|---------|
| 🟡 | **`go.mod` declares `go 1.25.0`**, but the issue says *"Set `go 1.23.4`"*. Align with the spec, or document the intentional bump (CI/teammates pinned to 1.23 would break). |
| 🟡 | **`.env.example` is missing `ALLOWED_ORIGINS`.** `config.go:158` reads it but it isn't documented. Acceptance criterion: *".env.example documents every config key the services need."* |
| 🟢 | **Heavy deps not merged yet** (Kafka/sarama, Midtrans, GCS, wkhtmltopdf). Expected — `go mod tidy` strips deps no code imports, and they belong to later issues. The config structs (`Kafka`, `Midtrans`, `GCS`) are already in place, which is the right groundwork. Just flagging that "merge all four `require` blocks" is effectively deferred. |

---

## Issue #2 — `pkg/` (database, redis, response, logger)

Clean: one Postgres pool, one Redis client, response envelope + pagination, logrus wrapper.

| Sev | Finding |
|-----|---------|
| 🟡 | **`postgres.go` hardcodes `sslmode=disable`** in the DSN — fine for local, not configurable for staging/prod. Consider a `DB_SSLMODE` key. |
| 🟡 | **GORM logger is always `logger.Info`** (`postgres.go:36`) — every SQL statement is logged regardless of env. Gate on `AppEnv` (Silent/Warn in prod). |
| 🟡 | **`response.HttpResponse` has a dead branch** (`response.go:59-63`): the `if ErrMappingFunc(...)` and `else` arms both do `message = param.Err.Error()`, so the mapping call is a no-op. Either use the mapping result (e.g. mask unmapped/internal errors with a generic message) or drop the branch. As-is, raw internal error strings are returned to clients, which can leak details. |
| 🟢 | **`RedisConfig.KeyPrefix` is unused** in `InitRedis`. The prefix is applied in `common/session.go` via `config.Config.Redis.KeyPrefix` directly, so the struct field is dead. Remove it or thread it through. |
| 🟢 | Success path in `HttpResponse` always sets `Message: http.StatusText(200)`, ignoring `param.Message` on success. Minor; fine if intentional. |

---

## Issue #3 — `internal/shared/` (config, middlewares, constants, common)

The config loader is clean and fails fast on missing required keys
(`SIGNATURE_KEY`, `DB_NAME`, `DB_USERNAME`, `JWT_SECRET_KEY`) — meets the spec well.
`Authenticate` correctly pins the JWT signing method to HMAC, and `CheckRole` properly
depends on the injected `IUserService` (`GetUserLogin`) rather than an HTTP client — good,
that's exactly the refactor the issue asked for. See **M1** above for the one design concern.

| Sev | Finding |
|-----|---------|
| 🟠 | **M1** — `Authenticate()` also requires the HMAC `X-Api-Key` (see above). |
| 🟡 | **`internal/shared/common/errors.go` is not gofmt-clean** (double blank line at 17-18). Run `gofmt -w .` — currently `gofmt -l .` flags this file. |
| 🟡 | **`validateAPIKey` uses a non-constant-time compare** (`apiKey != resultHash`, `middlewares.go:180`). Use `hmac.Equal` / `subtle.ConstantTimeCompare` to avoid timing leaks. Also there's no freshness window on `x-request-at`, so a captured `X-Api-Key` can be replayed indefinitely — consider rejecting stale timestamps. |
| 🟡 | **Wrong sentinel for a bad signing method** (`middlewares.go:200`): returns `common.ErrWrongPassword` when the JWT alg isn't HMAC. Use `ErrInvalidToken` / `ErrUnauthorized`. |
| 🟡 | **Role representation mismatch.** `constants.go` defines `Admin = 1`, `Customer = 2` (ints), but `CheckRole`/`UserResponse.Role` work with role *strings*. Pick one representation to avoid confusion when modules start calling `CheckRole`. |
| 🟢 | **`contains()`** (`middlewares.go:253`) does `strings.ToLower(r) == strings.ToLower(role)` — `strings.EqualFold(r, role)` is the idiomatic one-liner. |
| 🟢 | `common` package is well-organized (errors, session/JWT redis store, utils). `ErrMapping` compares by `.Error()` string — works, but `errors.Is` against the `AllErrors` set would be more robust if any error ever gets wrapped. |

---

## Suggested follow-ups (in priority order)

1. **Decide M1** — separate JWT auth from the HMAC `X-Api-Key` check so normal clients aren't forced to sign requests.
2. Run `gofmt -w .` (fixes `errors.go`).
3. Issue #1 cleanups: pin `go 1.23.4` (or document the bump); add `ALLOWED_ORIGINS` to `.env.example`.
4. Security polish: constant-time API-key compare + timestamp freshness; fix the `ErrWrongPassword` sentinel.
5. `pkg` polish: env-gate the GORM log level; mask unmapped errors in `HttpResponse`; consider `DB_SSLMODE`; drop the unused `RedisConfig.KeyPrefix`.
6. Settle the int-vs-string role representation before the user module (#4) lands.

None of these block the build; #1–#2 are the only items touching acceptance criteria (`.env.example` completeness and formatting).
