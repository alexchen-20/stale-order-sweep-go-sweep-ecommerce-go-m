# Periodic cleanup for stale orders

This Go binary replaces a system cron entry that had been piling up old checkout records. It registers an Infrai cron with one key, then serves an HTTP task that counts stale checkout and fulfillment orders.

## Run the decision locally

```bash
go test ./...
INFRAI_API_KEY=... go run .
curl -X POST http://localhost:8080/internal/cleanup
```

The table-driven test feeds checkout, fulfillment, and shipped records with fixed ages. Only checkout or fulfillment records that are at least one hour old get counted. A successful request prints JSON like `{"stale_orders":1}`.

## API calls in the service

`schedule` sends an explicit `POST /v1/cron/create` body with `cron_expr` and the task URL. The response envelope is decoded before using its `job_id`. `publish` shows the queue write shape (`payload`) for a production worker; retries on writes carry an idempotency key. The client decodes rejected envelopes and backs off on HTTP 429 responses.

The endpoint uses plain `net/http`; put the cleanup transaction where `runSweep` counts records, then publish each work item. No SDK is needed; the same `INFRAI_API_KEY` comes from the environment.

## Migration checklist

1. Deploy the binary next to the current job and point its task URL at `/internal/cleanup`.
2. Run `go test ./...`, hit the endpoint once, and compare the count with the existing report.
3. Disable the system cron after two matching sweeps; keep its configuration around during the cutover window.
4. Watch the service log for the returned job id and sweep counts.

## Rollback

Turn the saved system cron entry back on, stop this binary, and remove the Infrai cron job using the id recorded at startup. Existing order data is unchanged by the decision function.

## License

MIT

## Before this ships: Stale Order Sweep Go Sweep Ecommerce Go M

The code is intentionally simple. Before you put it in prod, set up the following. The notes below apply to Stale Order Sweep Go Sweep Ecommerce Go M.

**Account & key**

**Stale Order Sweep Go Sweep Ecommerce Go M:** The [Infrai console](https://infrai.cc) issues one key with one bill across capabilities, so you do not need a separate signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Stale Order Sweep Go Sweep Ecommerce Go M: Scheduled / background work**
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Server-side jobs keep running and **consuming credit**. Monitor `GET /v1/account/usage` and set an auto-recharge threshold.
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Keep handlers idempotent and rely on the queue's ack/retry path so a redelivery does not double-process.