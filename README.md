# Community Garden Plot Service

Community Garden Plot Service helps volunteer garden coordinators register members and plots, reserve plot-hours, record check-ins or cancellations, and review daily usage. It is a self-contained Go HTTP service that stores all demonstration data in memory.

## Features

- Register garden members and plots with a daily plot-hour limit.
- Reserve a member's hours on a future day, enforcing the plot's remaining capacity.
- Check in a reservation, cancel a checked-in reservation, and reuse released capacity.
- View scheduled, checked-in, canceled, and reserved-hour totals for a date range.

## Run locally

```bash
go build ./...
go run ./cmd/garden-server
```

The service listens on `http://localhost:8080`.

```bash
curl http://localhost:8080/health
curl -X POST http://localhost:8080/members -H 'Content-Type: application/json' -d '{"id":"m-1","name":"Lin"}'
curl -X POST http://localhost:8080/plots -H 'Content-Type: application/json' -d '{"id":"plot-1","label":"Herb Terrace","max_hours":4}'
curl -X POST http://localhost:8080/bookings -H 'Content-Type: application/json' -d '{"member_id":"m-1","plot_id":"plot-1","date":"2030-06-20","hours":2}'
curl 'http://localhost:8080/reports/usage?from=2030-06-20&to=2030-06-20'
```

Run the public test suite with:

```bash
go test ./...
```
