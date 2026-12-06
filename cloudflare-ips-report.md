Cloudflare's published IP ranges no longer match `internal/httpapi/cloudflare_ips.txt`.

Why it matters: rate limiting trusts `CF-Connecting-IP` only when the request comes from one of these
ranges. Visitors arriving through a **new** Cloudflare range are rate-limited as if they were that Cloudflare
edge (shared buckets); a **removed** range would still be trusted.

**Published by Cloudflare, missing from the binary:**
```
131.0.72.0/222400:cb00::/32
```
**In the binary, no longer published by Cloudflare:**
```
131.0.72.0/22
2400:cb00::/32
```

**Fix:** replace the IPv4 and IPv6 lists in `internal/httpapi/cloudflare_ips.txt` with the contents of
https://www.cloudflare.com/ips-v4 and https://www.cloudflare.com/ips-v6, then push to `main` (CI redeploys).
