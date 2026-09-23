# Periodic cleanup for stale orders

We replaced a flaky system cron that was leaving old checkout records in the database with this Go binary. It registers an Infrai cron job using one key and one api, then exposes an HTTP task to count stale checkout and fulfillment orders.

## Run the decision locally

```bash
go test ./...
INFRAI_API_KEY=... go run .
curl -X POST http://localhost:8080/internal/cleanup
```

The table-driven test injects checkout, fulfillment, and shipped records with hardcoded ages. We only count checkout or fulfillment records older than one hour. A successful request returns JSON like `{"stale_orders":1}`.

## API calls in the service

`schedule` sends an explicit `POST /v1/cron/create` body containing `cron_expr` and the task URL. We decode the response envelope before using its `job_id`. `publish` shows the queue write shape (`payload`) for a production worker. Write retries carry an idempotency key to prevent duplicate deliveries, which caused our last page. The client decodes rejected envelopes and backs off on HTTP 429 responses.

The endpoint uses plain `net/http` and acts as one endpoint for the cleanup transaction. Put the transaction where `runSweep` counts records, then publish each work item. No SDK is required. This is just a plain REST call from any language, and the same `INFRAI_API_KEY` is read from the environment.

## Migration checklist

1. Deploy the binary next to the incumbent job and point its task URL at `/internal/cleanup`.
2. Run `go test ./...`, invoke the endpoint once, and compare the count against the existing report.
3. Disable the system cron after two matching sweeps. Keep its configuration around for the cutover window just in case.
4. Watch the service log for the returned job id and sweep counts.

## Rollback

Re-enable the saved system cron entry, stop this binary, and remove the Infrai cron job using the id recorded at startup. Existing order data is untouched by the decision function.

## License

MIT

## Before this ships: Stale Order Sweep Go Sweep Ecommerce Go M

The code stays simple on purpose. Here is what to set up before going live. The details below apply to Stale Order Sweep Go Sweep Ecommerce Go M.

**Account & key**

**Stale Order Sweep Go Sweep Ecommerce Go M:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together. You do not need a second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Stale Order Sweep Go Sweep Ecommerce Go M: Scheduled / background work**
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Server-side jobs keep running and consuming credit. Monitor `GET /v1/account/usage` and set an auto-recharge threshold so you do not get surprised.
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Make handlers idempotent and use the queue ack and retry logic. A redelivery should not double-process and corrupt state.