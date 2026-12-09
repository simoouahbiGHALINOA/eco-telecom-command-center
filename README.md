# ECO Telecom Command Center

A standard-library Go operations core for telecom network inventory, service incidents, aggregate capacity, and time-based SLA reporting.

## What it does

- Validates network elements, technologies, operating state, capacity, and traffic utilization.
- Tracks incidents against inventory elements through response and resolution timestamps.
- Calculates nominal and effective network capacity; degraded elements contribute 60% of their nominal capacity and offline elements contribute none.
- Reports available versus unserved traffic capacity.
- Evaluates response and resolution targets, including breaches that remain open.

The project is an in-memory domain layer with no external service or database dependency. It can be integrated behind network-management APIs and operator dashboards.

## Run the demo

```powershell
go run ./cmd/demo
```

The demo prints a JSON capacity and SLA snapshot for a small multi-technology network.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project layout

- `internal/commandcenter`: network inventory, incident lifecycle, capacity, and SLA calculations.
- `cmd/demo`: runnable operations snapshot.
- `docs/architecture.md`: capacity formulas and SLA evaluation rules.
- `docs/index.html`: project overview published through GitHub Pages.

See [the architecture guide](docs/architecture.md) for status and timing semantics.
