# ExternalDNS - AdGuard Home Provider (Webhook)

[![License](https://img.shields.io/github/license/muhlba91/external-dns-provider-adguard?style=for-the-badge)](LICENSE.md)
[![Build status](https://img.shields.io/github/actions/workflow/status/muhlba91/external-dns-provider-adguard/verify.yml?style=for-the-badge)](https://github.com/muhlba91/external-dns-provider-adguard/actions/workflows/verify.yml)
[![Coverage](https://img.shields.io/coverallsCoverage/github/muhlba91/external-dns-provider-adguard?style=for-the-badge)](https://github.com/muhlba91/external-dns-provider-adguard/)
[![Scorecard](https://api.scorecard.dev/projects/github.com/muhlba91/external-dns-provider-adguard/badge?style=for-the-badge)](https://scorecard.dev/viewer/?uri=github.com/muhlba91/external-dns-provider-adguard)
[![Release date](https://img.shields.io/github/release-date/muhlba91/external-dns-provider-adguard?style=for-the-badge)](https://github.com/muhlba91/external-dns-provider-adguard/releases)
[![Contributors](https://img.shields.io/github/all-contributors/muhlba91/external-dns-provider-adguard?color=ee8449&style=for-the-badge)](#contributors)
<a href="https://www.buymeacoffee.com/muhlba91" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/default-orange.png" alt="Buy Me A Coffee" height="28" width="150"></a>

The AdGuard Home Provider Webhook for [ExternalDNS](https://github.com/kubernetes-sigs/external-dns) manages [AdGuard Home filtering rules](https://github.com/AdguardTeam/AdGuardHome/wiki/Hosts-Blocklists#adblock-style).

The provider is based on <https://github.com/ionos-cloud/external-dns-ionos-webhook>.

> [!WARNING]
> This provider can overwrite existing AdGuard Home filtering rules within its domain filter.
> Review the [limitations](#limitations) before deploying.

## Supported DNS Record Types

- `A`
- `AAAA`
- `CNAME`
- `TXT`
- `SRV`
- `NS`
- `PTR`
- `MX`

## AdGuard Home Filtering Rules

The provider manages AdGuard Home filtering rules in Adblock-style syntax, which can represent all supported DNS record types.

Each record is added in the format `|DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET,important` (without `,important` when `ADGUARD_SET_IMPORTANT_FLAG` is `false`). Examples:

```txt
|my.domain.com^$dnsrewrite=NOERROR;A;1.2.3.4,important
|my.domain.com^$dnsrewrite=NOERROR;AAAA;1111:2222::3,important
```

## Limitations

### Rule Ownership

> [!IMPORTANT]
> This provider takes ownership of all rules matching the format above within its configured domain filter.
> Define manually managed rules for filtered domains as `DNSEndpoint` objects with the ExternalDNS `crd` source enabled, or exclude those domains via domain filters.

AdGuard Home does not support inline comments for filtering rules, so the provider cannot distinguish its own rules from manual rules with the same syntax inside the configured domain filter.

Rules not matching the format above (for example, `|domain.to.block`) and rules outside the configured domain filter are not modified.

### Multiple ExternalDNS Instances

Multiple ExternalDNS instances can share one AdGuard Home server when each instance sets a unique `--txt-owner-id` and disjoint domain filters on the webhook container (`DOMAIN_FILTER`, `EXCLUDE_DOMAIN_FILTER`, `REGEXP_DOMAIN_FILTER` or `REGEXP_DOMAIN_FILTER_EXCLUSION`).

AdGuard Home's `/control/filtering/set_rules` API replaces the entire user rules list on every write, so concurrent updates from two instances can overwrite each other until the next reconciliation cycle. Use staggered `--interval` values across instances to reduce concurrent writes.

### Local CNAME Targets

AdGuard Home does not re-evaluate custom `$dnsrewrite` filtering rules when resolving a `CNAME` target and forwards the target lookup to upstream DNS servers instead ([AdGuardHome#8630](https://github.com/AdguardTeam/AdGuardHome/issues/8630)); if the target `A` or `AAAA` record only exists as an AdGuard Home filtering rule, queries return NXDOMAIN.

Workarounds:

- Add a domain-specific upstream override in AdGuard Home under Settings > DNS settings > Upstream DNS servers that points back to AdGuard Home's DNS address. Scope the override to the exact `CNAME` target FQDN rather than a whole zone because queries for non-existent subdomains under a self-referencing zone override loop until timeout.

  ```txt
  [/ingress.example.com/]127.0.0.1
  ```

- For Kubernetes Ingress resources that already expose a LoadBalancer IP, omit `external-dns.alpha.kubernetes.io/target` so ExternalDNS creates `A` or `AAAA` records directly.

## Migrations

> [!IMPORTANT]
> Skipping a migration version can leave stale rules or cause errors.
> Follow the listed upgrade paths without skipping a version.

### v11 to v12

v12 hardens rule parsing, URL validation, HTTP timeouts and header handling with breaking behavior changes:

- **TXT rule escaping and rollback**: v12 escapes `,` (`\,`) and `$` (`\$`) in `TXT` filtering rules for AdGuard Home's `urlfilter` parser. Downgrading to v11 after v12 writes rules loses ExternalDNS TXT ownership unless you manually remove the `\,` and `\$` escapes from the stored rules.
- **Existing unmanaged rules**: Existing unquoted `TXT` rules containing commas (for example DMARC or DKIM values), existing rules with an unescaped `$`, and rules with non-ASCII (IDN) domain names are now treated as unmanaged with a warning logged (legacy unquoted `heritage=external-dns,...` ownership rules remain managed). Because ExternalDNS sees those unmanaged records as missing, it writes a second escaped rule alongside any old unquoted `TXT` rule it can still recreate; delete the old rule manually in AdGuard Home. Invalid new records, such as non-ASCII IDN names, are skipped with a warning while ExternalDNS still receives a success response.
- **Logging (`LOG_FORMAT`)**: `LOG_FORMAT=text` selects text output; `LOG_FORMAT=test` (accepted in v11) now falls back to JSON.
- **Strict `ADGUARD_URL` validation**: `ADGUARD_URL` must use `http` or `https` with a non-empty hostname and must not contain query parameters or fragments, or startup fails.
- **HTTP timeouts**: Default server timeouts changed from unlimited to `10s` read (`SERVER_READ_TIMEOUT`) and `60s` write (`SERVER_WRITE_TIMEOUT`), and `ADGUARD_TIMEOUT` defaults to `15s`. ExternalDNS's default webhook client timeouts (`--webhook-provider-read-timeout` `5s` plus `--webhook-provider-write-timeout` `10s`) apply first; on slow AdGuard Home instances, raise those ExternalDNS flags and keep `SERVER_WRITE_TIMEOUT` above twice `ADGUARD_TIMEOUT`.
- **HTTP header status codes**: A missing `Content-Type` returns `415` (previously `406`), and an invalid `Accept` returns `406` (previously `415`). ExternalDNS sends the expected headers; custom webhook clients may need updates.
- **Liveness probe (`/livez`)**: `/livez` is available starting in v12.0.0; deployments pinned to v11.2.2 or older must keep `/healthz` for `livenessProbe`.

### v7 to v8

v8 introduces the `HEALTHZ_HOST` and `HEALTHZ_PORT` environment variables (defaults: `0.0.0.0` and `8080`) for compatibility with the official ExternalDNS [Helm chart](https://github.com/kubernetes-sigs/external-dns/tree/master/charts/external-dns).

**Attention**: if you use a customized Helm chart, adjust the probes accordingly.

### v5 to v6

v6 introduces the `ADGUARD_SET_IMPORTANT_FLAG` environment variable to add the `important` modifier to AdGuard Home rules (enabled by default).

To keep the previous v5 behavior, set `ADGUARD_SET_IMPORTANT_FLAG` to `false`.

### v4 to v5

v5 removes the automated migration from the v3 rule syntax to the v4 rule syntax.

**Attention**: skipping the upgrade to v4 leaves old rules dangling and causes inconsistencies.

### v3 to v4

In v3 the rule format was `||DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET`.

In v4 this changed to `|DNS.NAME^$dnsrewrite=NOERROR;RECORD_TYPE;TARGET` to fix subdomain handling.

v4 also introduced an automated migration from the old syntax to the new one. The provider read the old syntax when updating rules but ignored it when returning existing records to ExternalDNS, so ExternalDNS recreated those rules in the new syntax.

Run v4 long enough for ExternalDNS to migrate all old rules before upgrading to v5.

## Configuration

Key environment variables:

- `ADGUARD_URL`: AdGuard Home base URL (required; `/control/` is appended automatically if omitted)
- `ADGUARD_USER`: username for AdGuard Home HTTP Basic Auth
- `ADGUARD_PASSWORD`: password for AdGuard Home HTTP Basic Auth
- `ADGUARD_SET_IMPORTANT_FLAG`: append `,important` to managed rules (default: `true`)
- `DOMAIN_FILTER`: comma-separated list of managed domains on the webhook container
- `DRY_RUN`: log rule changes without modifying AdGuard Home (default: `false`)

All environment variables and defaults are defined in:

- [`internal/adguard/configuration.go`](internal/adguard/configuration.go)
- [`cmd/webhook/init/configuration/configuration.go`](cmd/webhook/init/configuration/configuration.go)
- [`cmd/webhook/init/logging/log.go`](cmd/webhook/init/logging/log.go)

## Kubernetes Deployment

The AdGuard Home webhook image is published to [ghcr.io/muhlba91/external-dns-provider-adguard](https://ghcr.io/muhlba91/external-dns-provider-adguard).

The following example deploys the webhook as a [sidecar container](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/) in the ExternalDNS pod using the official ExternalDNS Helm chart.

```bash
helm repo add external-dns https://kubernetes-sigs.github.io/external-dns/

kubectl create secret generic adguard-configuration --from-literal=url='<ADGUARD_URL>' --from-literal=user='<ADGUARD_USER>' --from-literal=password='<ADGUARD_PASSWORD>'

cat <<EOF > external-dns-adguard-values.yaml
provider:
  name: webhook
  webhook:
    image:
      repository: ghcr.io/muhlba91/external-dns-provider-adguard
      tag: v12.0.1 # x-release-please-version
    service:
      port: 8080
    securityContext:
      runAsNonRoot: true
      readOnlyRootFilesystem: true
      allowPrivilegeEscalation: false
      seccompProfile:
        type: RuntimeDefault
      capabilities:
        drop:
          - ALL
    livenessProbe:
      httpGet:
        path: /livez
        port: 8080
      initialDelaySeconds: 10
      timeoutSeconds: 5
    readinessProbe:
      httpGet:
        path: /healthz
        port: 8080
      initialDelaySeconds: 10
      timeoutSeconds: 5
    env:
      - name: ADGUARD_URL
        valueFrom:
          secretKeyRef:
            name: adguard-configuration
            key: url
      - name: ADGUARD_USER
        valueFrom:
          secretKeyRef:
            name: adguard-configuration
            key: user
      - name: ADGUARD_PASSWORD
        valueFrom:
          secretKeyRef:
            name: adguard-configuration
            key: password
      - name: LOG_LEVEL
        value: info
      - name: DRY_RUN
        value: "false"
EOF

helm install external-dns-adguard external-dns/external-dns -f external-dns-adguard-values.yaml
```

Restrict ingress to port 8080 (`/livez`, `/healthz` and `/metrics`) with a Kubernetes `NetworkPolicy` so only kubelet and metrics scrapers can reach it.

---

## Development

Tool versions (Go, actionlint, gitleaks, golangci-lint, goreleaser, rumdl) are managed with [mise](https://mise.jdx.dev): run `mise trust` and `mise install` once, then use `make check`, `make build`, `rumdl check`, `gitleaks git` and `actionlint`.

## Contributors

Thanks goes to these wonderful people ([emoji key](https://allcontributors.org/docs/en/emoji-key)):

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<table>
  <tbody>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://muehlbachler.io/"><img src="https://avatars.githubusercontent.com/u/653739?v=4?s=100" width="100px;" alt="Daniel Mühlbachler-Pietrzykowski"/><br /><sub><b>Daniel Mühlbachler-Pietrzykowski</b></sub></a><br /><a href="#maintenance-muhlba91" title="Maintenance">🚧</a> <a href="https://github.com/muhlba91/external-dns-provider-adguard/commits?author=muhlba91" title="Code">💻</a> <a href="https://github.com/muhlba91/external-dns-provider-adguard/commits?author=muhlba91" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/heyzling"><img src="https://avatars.githubusercontent.com/u/30411478?v=4?s=100" width="100px;" alt="heyzling"/><br /><sub><b>heyzling</b></sub></a><br /><a href="https://github.com/muhlba91/external-dns-provider-adguard/commits?author=heyzling" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/gabe565"><img src="https://avatars.githubusercontent.com/u/7717888?v=4?s=100" width="100px;" alt="Gabe Cook"/><br /><sub><b>Gabe Cook</b></sub></a><br /><a href="#ideas-gabe565" title="Ideas, Planning, & Feedback">🤔</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/wiiaam"><img src="https://avatars.githubusercontent.com/u/12459125?v=4?s=100" width="100px;" alt="wiiaam"/><br /><sub><b>wiiaam</b></sub></a><br /><a href="https://github.com/muhlba91/external-dns-provider-adguard/commits?author=wiiaam" title="Documentation">📖</a></td>
    </tr>
  </tbody>
</table>

<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind are welcome. To add a contributor (requires a local Node installation), run:

```bash
npx all-contributors-cli add <username> <contribution-types>
```
