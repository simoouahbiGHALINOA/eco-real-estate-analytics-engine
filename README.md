# ECO Real Estate Analytics Engine

A deterministic Go engine for monthly rental-portfolio performance. It calculates weighted occupancy and collection rates, property-level net operating income, expense ratios, annualized cap rates, and portfolio totals from validated property-month records.

## Run

```powershell
go run ./cmd/demo
```

The demo prints an illustrative November 2026 portfolio report as JSON. No database or third-party dependency is required.

## Metric definitions

- **Occupancy** = occupied units / total units.
- **Collection rate** = collected rent / billed rent.
- **NOI** = collected rent − operating costs (maintenance costs are separately reported; include them in operating costs if the source accounting convention treats them as operating expense).
- **Expense ratio** = operating costs / collected rent.
- **Annualized cap rate** = monthly NOI × 12 / asset value.

`Calculate` accepts records for one reporting month, validates values and unique property IDs, and returns property metrics sorted by ID.

## Verify

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

See [docs/architecture.md](docs/architecture.md) and [the project site](https://simoouahbighalinoa.github.io/eco-real-estate-analytics-engine/).
