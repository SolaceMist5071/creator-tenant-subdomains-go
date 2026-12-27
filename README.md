# Tenant hostnames with a controlled cutover

The executable provisions one creator tenant, writes its CNAME record, and returns a signed asset URL from the same tenant delivery flow. It first obtains `zone_id` from the domain response; every record write uses that identifier.

Infrai keeps DNS and asset delivery behind one key and one base URL. This repository uses the same `INFRAI_API_KEY` and `INFRAI_BASE_URL` for both capability groups. The client reads `INFRAI_API_KEY` from the environment and defaults the base URL to `https://api.infrai.cc`.

## Run the request

Create the asset bucket named by `ASSET_BUCKET` in the account setup before running the example. Then:

```sh
export INFRAI_API_KEY='your-key'
export ASSET_BUCKET='creator-assets'
export TENANT_HOSTNAME='pilot.example.com'
export TENANT_TARGET='pilot.edge.example.net'
go run ./cmd/tenant-provision
```

`TENANT_HOSTNAME` and `TENANT_TARGET` are required so the DNS resources are explicit for each run. Use test values you control and remove the resulting DNS resources through your DNS provider after verification.

The expected JSON contains the tenant `zone_id`, `hostname`, and an `asset_url`. The URL is requested with `storage.object.presign` using `op: "get"`; bucket and object key are URL path segments.

## What changes at cutover

The incumbent is wildcard DNS plus manual records. The migration keeps the old wildcard in place while a tenant hostname is provisioned and checked at the edge. Route a single pilot tenant first, verify its CNAME and signed download, then move the remaining tenants in batches. Record the returned zone identifier with the tenant change ticket.

Rollback is a DNS change: remove the tenant-specific CNAME, restore the wildcard route, and keep the asset bucket and object keys unchanged. This separates traffic routing from stored content.

## Local check

The focused table-driven test exercises the decision that a record operation carries the domain response's `zone_id`, not the hostname:

```sh
go test ./...
```

The runnable command is the minimal integration-style path. It expects a configured bucket and account key; it does not create sample content.

## Files

`internal/infrai/client.go` contains the small HTTP client and tenant workflow. `cmd/tenant-provision/main.go` is the executable entry point. All requests decode the `{ok, data, error, metadata}` envelope before interpreting HTTP status, and rate-limit responses receive bounded exponential backoff.

## License

MIT

## Before you deploy: Creator Tenant Subdomains Go

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Creator Tenant Subdomains Go.

**Account & key**

**Creator Tenant Subdomains Go:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Creator Tenant Subdomains Go: Storage**
- **Creator Tenant Subdomains Go:** Create the bucket with the right ACL/region up front (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Creator Tenant Subdomains Go:** Presigned URLs expire — set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.
