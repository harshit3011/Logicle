#!/usr/bin/env bash
# Compares Cloudflare's published IP ranges with the list embedded in the binary.
#   usage: check-cloudflare-ips.sh [path/to/cloudflare_ips.txt]
# Exit codes: 0 = identical, 1 = they differ (report written), 2 = couldn't download the lists.
# Writes a Markdown report to $REPORT (default: cloudflare-ips-report.md) when they differ.
set -euo pipefail
embedded="${1:-internal/httpapi/cloudflare_ips.txt}"
report="${REPORT:-cloudflare-ips-report.md}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

for v in 4 6; do
  if ! curl -fsS --retry 3 --retry-delay 5 --max-time 20 "https://www.cloudflare.com/ips-v$v" -o "$work/v$v"; then
    echo "::error::Could not download https://www.cloudflare.com/ips-v$v. Nothing was compared; this is not a range change."
    exit 2
  fi
done

# Normalise: one CIDR per line, no comments or blanks, lowercase, sorted.
norm() { sed -e 's/#.*//' -e 's/[[:space:]]//g' | tr 'A-Z' 'a-z' | grep -v '^$' | sort -u; }
{ cat "$work/v4"; echo; cat "$work/v6"; echo; } | norm > "$work/published" # the files lack a trailing newline
norm < "$embedded" > "$work/embedded"

if [[ "$(wc -l < "$work/published")" -lt 10 ]]; then
  echo "::error::Cloudflare's lists look truncated ($(wc -l < "$work/published") ranges). Nothing was compared."
  exit 2
fi

added="$(comm -13 "$work/embedded" "$work/published")"
removed="$(comm -23 "$work/embedded" "$work/published")"
if [[ -z "$added" && -z "$removed" ]]; then
  echo "Cloudflare IP ranges match $embedded ($(wc -l < "$work/published") ranges)."
  exit 0
fi

{
  echo "Cloudflare's published IP ranges no longer match \`$embedded\`."
  echo
  echo "Why it matters: rate limiting trusts \`CF-Connecting-IP\` only when the request comes from one of these"
  echo "ranges. Visitors arriving through a **new** Cloudflare range are rate-limited as if they were that Cloudflare"
  echo "edge (shared buckets); a **removed** range would still be trusted."
  echo
  if [[ -n "$added" ]]; then
    echo "**Published by Cloudflare, missing from the binary:**"
    echo '```'; echo "$added"; echo '```'
  fi
  if [[ -n "$removed" ]]; then
    echo "**In the binary, no longer published by Cloudflare:**"
    echo '```'; echo "$removed"; echo '```'
  fi
  echo
  echo "**Fix:** replace the IPv4 and IPv6 lists in \`$embedded\` with the contents of"
  echo "https://www.cloudflare.com/ips-v4 and https://www.cloudflare.com/ips-v6, then push to \`main\` (CI redeploys)."
} > "$report"

cat "$report"
[[ -n "$added" ]] && echo "::error::Cloudflare published ranges not in $embedded: $(echo $added | tr '\n' ' ')"
[[ -n "$removed" ]] && echo "::error::$embedded has ranges Cloudflare no longer publishes: $(echo $removed | tr '\n' ' ')"
exit 1
