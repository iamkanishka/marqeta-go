# marqeta-go

Production-grade Go SDK for the [Marqeta](https://www.marqeta.com) Core, Credit, and DiVA APIs.

- **Complete**: Core API (~20 resources), Credit platform (21 resources), DiVA analytics (18 views + 10 Credit views)
- **Zero dependencies**: Standard library only — nothing to audit, pin, or update
- **Go 1.25+**: First-class `iter.Seq2` iterators for lazy pagination with `range`
- **Race-safe**: All packages pass `go test -race`
- **Structured errors**: Typed `Kind`-based error hierarchy with `errors.Is` / `errors.As` support
- **Automatic retry**: Exponential backoff with jitter, honoring `Retry-After`
- **Telemetry hooks**: `OnRequest` / `OnResponse` / `OnRetry` callbacks for logging and APM

## Install

```bash
go get github.com/iamkanishka/marqeta-go
```

Requires Go 1.25 or later.

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    marqeta "github.com/iamkanishka/marqeta-go"
    "github.com/iamkanishka/marqeta-go/core"
    "github.com/iamkanishka/marqeta-go/pagination"
)

func main() {
    client, err := marqeta.New(
        os.Getenv("MARQETA_APP_TOKEN"),
        os.Getenv("MARQETA_ADMIN_TOKEN"),
        // marqeta.WithBaseURL("https://your-program-api.marqeta.com/v3"), // for production
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Create a user
    user, err := client.Core.Users.Create(ctx, &core.CreateUserRequest{
        FirstName: "Jane",
        LastName:  "Doe",
        Email:     "jane@example.com",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Created user:", user.Token)

    // Issue a card
    card, err := client.Core.Cards.Create(ctx, &core.CreateCardRequest{
        UserToken:        user.Token,
        CardProductToken: "cp_01",
    }, false)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Issued card:", card.Token, "last4:", card.LastFour)

    // Lazy-paginate all transactions with a range loop (Go 1.25+)
    for txn, err := range pagination.All(ctx, client.Core.Transactions.List, core.TransactionListParams{}) {
        if err != nil {
            log.Fatal(err)
        }
        fmt.Printf("txn %s: %.2f %s\n", txn.Token, txn.Amount, txn.CurrencyCode)
    }
}
```

## Pagination

Every list endpoint returns `*pagination.Page[T]`. Use the helpers in the `pagination` package to avoid hand-rolling loops:

```go
// Collect everything into a slice (loads all into memory)
users, err := pagination.Collect(ctx, client.Core.Users.List, core.UserListParams{})

// Lazy range loop — only fetches the next page when needed
for user, err := range pagination.All(ctx, client.Core.Users.List, core.UserListParams{}) {
    if err != nil { log.Fatal(err) }
    fmt.Println(user.Email)
}

// Take the first N records without fetching further pages
recent, err := pagination.Take(ctx, client.Core.Transactions.List,
    core.TransactionListParams{}, 10)

// Iterate over whole pages (for access to page-level metadata)
for page, err := range pagination.Pages(ctx, client.Core.Users.List, core.UserListParams{}) {
    if err != nil { log.Fatal(err) }
    fmt.Printf("page %d–%d (more: %v)\n", page.StartIndex, page.EndIndex, page.IsMore)
}
```

## Error handling

All errors are `*marqerr.Error` with a structured `Kind` field:

```go
import (
    "errors"
    marqerr "github.com/iamkanishka/marqeta-go/errors"
)

_, err := client.Core.Users.Get(ctx, "missing_token")
if err != nil {
    var merr *marqerr.Error
    if errors.As(err, &merr) {
        fmt.Println(merr.Kind)       // e.g. KindNotFound
        fmt.Println(merr.HTTPStatus) // 404
        fmt.Println(merr.RequestID)  // for Marqeta support
        fmt.Println(merr.FieldErrors)// for validation errors
    }
}

// Or use the sentinel pattern:
if errors.Is(err, marqerr.KindNotFound.Sentinel()) {
    // resource doesn't exist
}
if errors.Is(err, marqerr.KindRateLimit.Sentinel()) {
    // will be auto-retried if MaxRetries > 0
}
```

| Kind                 | HTTP Status | Retried? |
| -------------------- | ----------- | -------- |
| `KindValidation`     | 400, 422    | No       |
| `KindAuthentication` | 401         | No       |
| `KindAuthorization`  | 403         | No       |
| `KindNotFound`       | 404         | No       |
| `KindConflict`       | 409         | No       |
| `KindRateLimit`      | 429         | **Yes**  |
| `KindServer`         | 5xx         | **Yes**  |
| `KindNetwork`        | —           | **Yes**  |
| `KindDecode`         | —           | No       |

## Webhooks

```go
import (
    "github.com/iamkanishka/marqeta-go/webhook"
)

func handleWebhook(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)

    sig := r.Header.Get("X-Marqeta-Signature")
    if !webhook.VerifySignature(body, sig, os.Getenv("WEBHOOK_SECRET")) {
        http.Error(w, "invalid signature", http.StatusUnauthorized)
        return
    }

    event, err := webhook.ParseEvent(body)
    if err != nil {
        http.Error(w, "bad payload", http.StatusBadRequest)
        return
    }

    switch {
    case event.IsTransaction():
        // handle transaction.* events
    case event.IsCardTransition():
        // handle cardtransition.* events
    }

    w.WriteHeader(http.StatusOK)
}
```

## Gateway JIT Funding

```go
import "github.com/iamkanishka/marqeta-go/jit"

func jitHandler(w http.ResponseWriter, r *http.Request) {
    var req jit.Request
    json.NewDecoder(r.Body).Decode(&req)

    if !jit.IsActionable(&req) {
        json.NewEncoder(w).Encode(jit.BuildAck(&req))
        return
    }

    balance, err := fetchBalance(jit.UserToken(&req))
    if err != nil || balance < jit.Amount(&req) {
        json.NewEncoder(w).Encode(jit.BuildDecline(&req, jit.DeclineInsufficientFunds, ""))
        return
    }

    json.NewEncoder(w).Encode(jit.BuildApproval(&req, nil))
}
```

## Credit platform

```go
account, err := client.Credit.Accounts.Create(ctx, &credit.CreateAccountRequest{
    UserToken:   user.Token,
    BundleToken: "bundle_01",
    CreditLimit: 500000, // in cents
})

balance, err := client.Credit.Accounts.Balance(ctx, account.Token)
fmt.Printf("Available: %d / %d\n", balance.AvailableCredit, balance.CreditLimit)

payment, err := client.Credit.Payments.Create(ctx, account.Token, &credit.CreatePaymentRequest{
    Amount: 10000,
})

// Stream all payments with lazy pagination
for payment, err := range pagination.All(ctx,
    func(ctx context.Context, p credit.PaymentListParams) (*pagination.Page[credit.Payment], error) {
        return client.Credit.Payments.List(ctx, account.Token, p)
    },
    credit.PaymentListParams{}) {
    // ...
}
```

## DiVA analytics

```go
// Core views
for rec, err := range client.DiVA.Authorizations.All(ctx, diva.DivaParams{
    StartDate: "2025-01-01",
    EndDate:   "2025-01-31",
}) {
    if err != nil { log.Fatal(err) }
    // rec is map[string]any
}

// Credit views (nested)
stmts, err := client.DiVA.Credit.Statements.Collect(ctx, diva.DivaParams{})
```

## Telemetry

```go
client, err := marqeta.New(appToken, adminToken,
    marqeta.WithOnRequest(func(e transport.Event) {
        log.Printf("→ %s %s (attempt %d)", e.Method, e.Path, e.Attempt)
    }),
    marqeta.WithOnResponse(func(e transport.ResponseEvent) {
        log.Printf("← %d %s in %v", e.Status, e.Path, e.Duration)
    }),
    marqeta.WithOnRetry(func(e transport.RetryEvent) {
        log.Printf("⟳ retry #%d for %s: %v", e.NextAttempt, e.Path, e.Err)
    }),
)
```

## Configuration

| Option                  | Default      | Description                      |
| ----------------------- | ------------ | -------------------------------- |
| `WithBaseURL(url)`      | sandbox URL  | API base URL                     |
| `WithHTTPClient(c)`     | 30 s timeout | Custom HTTP client               |
| `WithMaxRetries(n)`     | 3            | Max retry attempts               |
| `WithRetryBaseDelay(d)` | 500 ms       | Initial backoff                  |
| `WithRetryMaxDelay(d)`  | 10 s         | Maximum backoff                  |
| `WithRetryJitter(bool)` | true         | Add random jitter                |
| `WithDefaultHeaders(h)` | none         | Headers added to every request   |
| `WithOnRequest(fn)`     | nil          | Pre-request telemetry callback   |
| `WithOnResponse(fn)`    | nil          | Post-response telemetry callback |
| `WithOnRetry(fn)`       | nil          | Pre-retry telemetry callback     |

## Development

```bash
go test ./... -race         # run all tests with race detector
go vet ./...                # static analysis
gofmt -l .                  # check formatting (should print nothing)
go build ./...              # verify compilation
```

## License

MIT
