# Telecom operations architecture

The command center is a standard-library-only Go domain package. `NewCenter` accepts a validated inventory and SLA policy. Incidents reference inventory elements and carry timestamps; capacity and SLA reports are derived from the current state.

## Network inventory and capacity

Each `Element` records its technology, nominal Mbps capacity, measured utilization, and operational state. Utilization must be non-negative and no greater than nominal capacity.

| Inventory state | Capacity contribution |
| --- | --- |
| `online` | 100% of nominal Mbps |
| `degraded` | 60% of nominal Mbps |
| `offline` | 0 Mbps |

`CapacityReport` aggregates nominal capacity, operational capacity, utilization, unserved load, and remaining available capacity. Available capacity never goes below zero; when utilization exceeds the effective capacity, the excess is reported separately as unserved traffic.

## Incident lifecycle and SLA

An incident is opened against a known network element with a severity and opening timestamp. `RespondToIncident` and `ResolveIncident` record timestamps and reject invalid ordering or repeated lifecycle transitions. A `SLAPolicy` supplies positive response and resolution targets.

`SLA(now)` treats a response or resolution at the exact target boundary as compliant. Completed incidents contribute to evaluated/met counts. An unanswered incident past its response target is counted as a response breach; an unresolved incident past its resolution target is counted as an open resolution breach. `ActiveIncidents` includes unresolved incidents.

## Integration boundary

The package intentionally has no network listener, persistence, or vendor-specific telemetry dependency. An adapter can update inventory from OSS/NMS sources, persist incident timestamps, and expose these deterministic reports to operator dashboards.

## Verification

Tests cover state-adjusted capacity, unserved load, incident time ordering, open and completed SLA targets, unknown inventory references, and invalid policies.
