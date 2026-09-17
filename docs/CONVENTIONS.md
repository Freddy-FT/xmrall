# Conventions

Design philosophy: Ousterhout's *A Philosophy of Software Design*. Every
module should be **deep** — substantial implementation behind a simple
interface. If adding a feature requires touching N files, ask whether a
shared interface can reduce that to one. When in doubt, pull complexity
downward.

---

# Go Backend Conventions

## Package layout

Each domain lives in `internal/<domain>/` and owns exactly three files:

| File            | Responsibility                                            |
|-----------------|-----------------------------------------------------------|
| `service.go`    | Business logic. The only caller of `db.Querier`.          |
| `handler.go`    | Thin HTTP adapter. Parse → call Service → format.         |
| `service_test.go` / `handler_test.go` | Tests for the above.          |

Extra files are allowed when they represent a real abstraction boundary
(e.g. `kms.go` in `wallet/` owns the `KMSClient` interface and stub).
Don't add files just to split line count.

---

## Service shape

```go
// ErrXxx sentinels — one per distinct failure callers need to switch on.
// Named <package>.ErrXxx, not errors.New("something") at call sites.
var ErrNotFound = errors.New("<domain>: not found")

// Service holds only the interfaces it actually needs.
type Service struct {
    q   db.Querier  // always present
    kms KMSClient   // only in packages that encrypt
    lws LWSClient   // only in packages that touch LWS
}

// NewService is the only constructor. No setters, no options struct unless
// there are genuinely ≥5 parameters.
func NewService(q db.Querier) *Service { return &Service{q: q} }

// Methods: business-meaningful names, not CRUD verbs where possible.
// Error wrapping: fmt.Errorf("<pkg>.Service.<Method>: <step>: %w", err)
// This makes the call chain visible in logs without a stack trace library.
func (s *Service) Create(ctx context.Context, ...) (db.X, error) { ... }
```

**Sentinels**: define one per failure that a handler or middleware needs to
switch on (`errors.Is`). Don't define them for errors that are always
wrapped and re-raised — only for errors that become distinct HTTP status
codes or that tests assert via `ErrorIs`.

**Error wrapping format**: `"<pkg>.Service.<Method>: <step>: %w"`.
Examples:
- `"wallet.Service.Create: encrypt: %w"`
- `"invoice.Service.Create: db: %w"`
- `"org.Service.CreateOrganisation: %w"`

---

## Handler shape

```go
// Handler holds only *Service — never db.Querier directly.
type Handler struct { svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Each method: decode → validate → call svc → encode. Nothing else.
// Error mapping: ErrNotFound → 404, ErrXxx → appropriate status.
// All non-2xx: {"error":{"code":"snake_case","message":"human text"}}
func (h *Handler) CreateFoo(w http.ResponseWriter, r *http.Request) {
    var req fooRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
        return
    }
    // ... validate ...
    result, err := h.svc.Create(r.Context(), ...)
    if err != nil {
        if errors.Is(err, ErrNotFound) {
            writeError(w, http.StatusNotFound, "not_found", "...")
            return
        }
        writeError(w, http.StatusInternalServerError, "internal", "...")
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(toResponse(result))
}
```

Response types (`fooRequest`, `fooResponse`) are package-private structs
in `handler.go`. They are not shared across packages — each handler owns
its own wire shape.

---

## Narrow-interface dependencies

When a package depends on only a subset of another package's type, declare
a local interface rather than importing the concrete type. This makes the
dependency explicit and keeps the package testable in isolation.

```go
// In middleware/auth.go — depends on apikey.Service but only needs Validate.
type ValidatorService interface {
    Validate(ctx context.Context, token string) (db.ApiKey, error)
}
```

```go
// In wallet/service.go — depends on lws.Client but only needs RegisterAccount.
type LWSClient interface {
    RegisterAccount(ctx context.Context, address string) error
}
```

The rule: if you only need one method from an imported type, declare a
one-method interface locally. The concrete type satisfies it at the wiring
point in `main.go`.

---

## Route registration

Each `Handler` owns a `Routes(r chi.Router)` method that registers all of
its paths onto the provided sub-router. `main.go` never lists individual
route paths — it only composes sub-routers and calls `handler.Routes(r)`.

```go
// In internal/invoice/handler.go
func (h *Handler) Routes(r chi.Router) {
    r.Post("/invoices", h.CreateInvoice)
    r.Get("/invoices/{id}", h.GetInvoice)
    r.Get("/invoices", h.ListInvoices)
}
```

```go
// In main.go — wires middleware groups, then delegates to handler.Routes
r.Route("/api/v1", func(r chi.Router) {
    r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
    invoiceHandler.Routes(r)
})
r.Route("/internal/v1", func(r chi.Router) {
    orgHandler.Routes(r)
    walletHandler.Routes(r)
    apiKeyHandler.Routes(r)
})
```

Rule: path strings live in exactly one place — the handler package that
implements them. `main.go` is responsible for middleware grouping and DI
wiring only, not individual routes.

---

## DI wiring in `main.go`

`main.go` is the only place that knows all concrete types. The pattern is:

```go
func newRouter(pool *pgxpool.Pool, cfg config) http.Handler {
    queries := db.New(pool)           // one Queries, shared everywhere

    orgSvc     := org.NewService(queries)
    orgHandler := org.NewHandler(orgSvc)

    lwsClient   := lws.NewClient(cfg.LWSURL)
    walletSvc   := wallet.NewService(queries, &stubKMSClient{}, lwsClient)
    walletHandler := wallet.NewHandler(walletSvc)
    // ... etc.

    r := chi.NewRouter()
    // ... call handler.Routes(r) for each handler ...
    return r
}
```

Rules:
- `db.New(pool)` is called once; the same `*db.Queries` is passed to every
  `NewService` call.
- Services are created before handlers.
- Middleware that needs a service (e.g. `RequireAPIKey`) receives the
  service, not the handler.
- No global variables. No `init()` side effects.

---

## Test helpers: `internal/testutil`

`testutil` is the **only** place that implements `db.Querier` for tests.
Every service test and handler test embeds `testutil.FakeQuerier` and
overrides only the methods it actually exercises.

### Why this matters

`db.Querier` is generated by sqlc and grows with every new SQL query. Without
a shared base, adding one new query requires N changes across all test
packages. With a shared base, it requires exactly one change in `testutil`.

### Using `testutil.FakeQuerier`

```go
// testutil exports a no-op base that satisfies db.Querier.
// Every method returns a zero value and nil error by default.
type FakeQuerier struct{}

func (f *FakeQuerier) CreateOrganisation(...) (db.Organisation, error) { return db.Organisation{}, nil }
// ... one no-op stub per db.Querier method ...
```

In your test package, embed it and override only what you test:

```go
type fakeQuerier struct {
    testutil.FakeQuerier          // satisfies all Querier methods
    wallets        map[string]db.Wallet
    forceCreateErr error
}

// Override only the methods wallet.Service actually calls:
func (f *fakeQuerier) CreateWallet(...) (db.Wallet, error) { ... }
func (f *fakeQuerier) GetWallet(...) (db.Wallet, error)    { ... }
func (f *fakeQuerier) ListWalletsByOrg(...) ([]db.Wallet, error) { ... }
```

Unimplemented methods either `panic("not expected in this test")` (if you
want to catch accidental calls) or fall through to the no-op base (if
irrelevant). The choice is a local test-design decision — the important
thing is that the stub does not need updating when new Querier methods are
added.

### Stub naming conventions

| Type         | Name          | Where defined       |
|--------------|---------------|---------------------|
| DB fake      | `fakeQuerier` | per-package `*_test.go` |
| KMS stub     | `stubKMS`     | per-package `*_test.go` (wallet only) |
| LWS stub     | `stubLWS`     | per-package `*_test.go` (wallet only) |
| API key stub | `stubAPIKeyService` | `middleware` tests |

Only stubs for interfaces that the package under test actually depends on.
No "kitchen sink" stubs that implement everything even when unused.

---

## ID minting

Each service that creates a cross-boundary entity is responsible for
minting its own ID using the prefix scheme from `docs/DOMAIN-MODEL.md`:

```go
id := "wallet_" + uuid.New().String()
id := "org_" + uuid.New().String()
id := "invoice_" + uuid.New().String()
id := "apikey_" + uuid.New().String()
id := "idemkey_" + uuid.New().String()
```

The ID is never passed in from outside; callers receive it in the returned
row. This keeps minting logic in one place per entity type.

---

## Context propagation

All service methods and DB calls take `context.Context` as the first
parameter. Handlers pass `r.Context()` through unchanged. No package
stores a context in a struct field.

---

## Error handling: define errors out of existence

Before adding an error branch, ask whether the design can make the case
impossible instead. Examples:
- Validate inputs at the handler boundary so the service never receives
  invalid data (no defensive nil-checks in service methods).
- Use `errors.Is` with package sentinels at the handler — never string
  matching.
- Collapse "not found" and "wrong-org" into the same `ErrNotFound` so
  callers can't accidentally leak existence (D8 in `docs/DECISIONS.md`).

---

## Logging

Use `log/slog` (stdlib). No logging inside `internal/` packages — log at
the boundary (`main.go`, or middleware). Services and handlers return errors
up the stack; callers decide whether and how to log them.

---

## What lives where (quick reference)

| Concern                          | Lives in                        |
|----------------------------------|---------------------------------|
| SQL queries (generated)          | `db/` — do not edit manually    |
| SQL source                       | `queries/*.sql`                 |
| Migrations                       | `migrations/`                   |
| Business logic                   | `internal/<domain>/service.go`  |
| HTTP parsing + response shaping  | `internal/<domain>/handler.go`  |
| Route path strings               | `internal/<domain>/handler.go` (via `Routes` method) |
| Auth middleware                  | `internal/middleware/auth.go`   |
| Middleware grouping + DI wiring  | `main.go`                       |
| Test doubles for db.Querier      | `internal/testutil/`            |
| Domain terminology               | `docs/DOMAIN-MODEL.md`          |
| Architecture + API surface       | `docs/ARCHITECTURE.md`          |
| Decision rationale               | `docs/DECISIONS.md`             |
