# Bidly

A small real-time bidding (RTB) server written in Go. Bidly accepts OpenRTB-style bid requests, matches them against in-memory ad campaigns by country, OS and bid floor, and answers with the highest eligible bid — or `204 No Content` when nothing qualifies.

## Run

```bash
go run ./cmd/bidly
```

The server listens on `:8080` by default. Set `BIDLY_ADDR` to change it.

## Try it

```bash
curl -X POST localhost:8080/bid -d '{
  "id": "req-1",
  "imp": [{"id": "1", "bidfloor": 1.0}],
  "device": {"os": "android", "geo": {"country": "TUR"}}
}'
```

| Case | Response |
|---|---|
| A campaign matches and beats the floor | `200` with a bid response |
| No campaign qualifies | `204 No Content` |
| Malformed JSON, missing `id` or `imp` | `400 Bad Request` |
| Evaluation misses the `tmax` deadline | `204 No Content` |

Each impression is evaluated in its own goroutine. The request deadline is `tmax` (default 100 ms) minus a 10 ms network reserve.

## Test

```bash
go test -race ./...
```

## Structure

```
cmd/bidly          entrypoint, graceful shutdown
internal/openrtb   bid request / response types
internal/campaign  campaign targeting and selection
internal/server    HTTP handlers
```

## Roadmap

- [x] `/bid` endpoint with campaign matching
- [x] Per-request deadlines (`tmax`) with context and goroutines
- [x] Unit tests
- [ ] Load tests
- [ ] Redis-backed budget and frequency capping
- [ ] Docker image and CI
