# Real Estate Analytics Architecture

This dependency-free Go package computes deterministic monthly metrics from one record per property. The input is an explicit reporting snapshot, so results are reproducible and do not depend on clock time or event arrival order.

## Input contract

Each `PropertyMonth` contains a period (`YYYY-MM`), unit counts, billed and collected rents, operating costs, maintenance costs, and asset value. `Calculate` rejects empty input, duplicate properties, mixed periods, invalid money/unit values, occupancy above capacity, and non-positive asset values.

## Measures

The engine computes occupancy and rent collection rates, NOI (`collected rent − operating costs`), expense ratio, annualized cap rate, and additive portfolio totals. Portfolio percentages are weighted by their underlying totals; property output is sorted by ID for stable reports. Maintenance costs are tracked independently from operating costs to support the owner's accounting policy.

`cmd/demo` runs the included sample portfolio and writes the resulting report as JSON. A production integration can supply records from a ledger or property system without changing the calculation package.
