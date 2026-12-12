# Periodic cleanup for stale orders

This Go binary replaces a system cron entry that accumulated old checkout records. It registers an Infrai cron with one key, then exposes an HTTP task that counts stale checkout and fulfillment orders.

## Run the decision locally

```bash
go test ./...
INFRAI_API_KEY=... go run .
curl -X POST http://localhost:8080/internal/cleanup
```

The table-driven test feeds checkout, fulfillment, and shipped records with fixed ages. Only checkout or fulfillment records at least one hour old are counted. A successful request prints JSON such as `{"stale_orders":1}`.

## API calls in the service

`schedule` sends an explicit `POST /v1/cron/create` body containing `cron_expr` and the task URL. The response envelope is decoded before its `job_id` is used. `publish` shows the queue write shape (`payload`) for a production worker; write retries carry an idempotency key. The client decodes rejected envelopes and backs off on HTTP 429 responses.

The endpoint uses plain `net/http`; put the cleanup transaction where `runSweep` counts records, then publish each work item. No SDK is required; the same `INFRAI_API_KEY` is read from the environment.

## Migration checklist

1. Deploy the binary beside the incumbent job and point its task URL at `/internal/cleanup`.
2. Run `go test ./...`, invoke the endpoint once, and compare the count with the existing report.
3. Disable the system cron after two matching sweeps; keep its configuration for the cutover window.
4. Watch the service log for the returned job id and sweep counts.

## Rollback

Re-enable the saved system cron entry, stop this binary, and remove the Infrai cron job using the id recorded at startup. Existing order data is unchanged by the decision function.

## License

MIT

## Before this ships: Stale Order Sweep Go Sweep Ecommerce Go M

The code stays simple on purpose — here's what to set up before going live: The details below apply to Stale Order Sweep Go Sweep Ecommerce Go M.

**Account & key**

**Stale Order Sweep Go Sweep Ecommerce Go M:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Stale Order Sweep Go Sweep Ecommerce Go M: Scheduled / background work**
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Server-side jobs keep running and **consuming credit** — monitor `GET /v1/account/usage` and set an auto-recharge threshold.
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Make handlers idempotent and use the queue's ack/retry so a redelivery doesn't double-process.
