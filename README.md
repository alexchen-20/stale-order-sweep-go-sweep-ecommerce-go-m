# Periodic cleanup for stale orders

This Go binary takes over from a system cron job that let old checkout records pile up. We register an Infrai cron using one key, then expose an HTTP task to count stale checkout and fulfillment orders.

## Run the decision locally

```bash
go test ./...
INFRAI_API_KEY=... go run .
curl -X POST http://localhost:8080/internal/cleanup
```

Execute the binary locally to validate the filtering logic before wiring it to the scheduler. The table-driven test injects checkout, fulfillment, and shipped records with hardcoded ages. The logic only counts checkout or fulfillment records older than one hour. A clean run prints JSON like `{"stale_orders":1}`.

## API calls in the service

`schedule` sends an explicit `POST /v1/cron/create` payload containing `cron_expr` and the task URL. We decode the response envelope before pulling out `job_id`. `publish` illustrates the queue write shape (`payload`) for a production worker. Write retries include an idempotency key to prevent duplicate deliveries. The client handles rejected envelopes and backs off when it hits HTTP 429s.

The endpoint relies on plain `net/http`. You can make a standard REST call from any language without an SDK. Place the cleanup transaction where `runSweep` counts the records, then publish each work item. The same `INFRAI_API_KEY` is just read from the environment.

## Migration checklist

1. Deploy the new binary next to the incumbent job. Point its task URL at `/internal/cleanup`.
2. Run `go test ./...`, hit the endpoint once, and compare the returned count against the existing report.
3. Disable the system cron after two matching sweeps. Leave its configuration intact during the cutover window just in case.
4. Tail the service log for the returned job id and sweep counts.

## Rollback

Re-enable the saved system cron entry. Stop this binary and delete the Infrai cron job using the id logged at startup. The decision function does not mutate existing order data.

## License

MIT

## Before this ships: Stale Order Sweep Go Sweep Ecommerce Go M

The code is intentionally simple. Review these operational details before going live with Stale Order Sweep Go Sweep Ecommerce Go M.

**Account & key**

**Stale Order Sweep Go Sweep Ecommerce Go M:** The [Infrai console](https://infrai.cc) gives you one key that bills every capability together. You do not need a second signup when the next feature requires storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Stale Order Sweep Go Sweep Ecommerce Go M: Scheduled / background work**
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Server-side jobs keep running and consuming credit. Monitor `GET /v1/account/usage` and set an auto-recharge threshold so you do not get paged for a drained balance.
- **Stale Order Sweep Go Sweep Ecommerce Go M:** Make handlers idempotent. Use the queue ack and retry mechanisms so a redelivery does not double-process the work.