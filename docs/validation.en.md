# Preflight checks

[한국어](validation.md) | **English**

UPI Forge checks that each node belongs to the intended cluster and that
existing files use the expected certificates. This guide explains when the
checks run, how to resolve failures, and which checks you can skip.
CLI examples retain the original Korean messages so you can search your logs.

## At a glance

| Check | When | Can you skip it? |
|---|---|---|
| Hostname domain | `ignition` / `iso` / `boot` | No |
| DNS records | `ignition` | `--skip-dns-check` |
| Target cluster (`oc` login) | `prepare` / `ignition` | Only `prepare` can continue after a failed check, and only with a configured version |
| Ignition structure and identity | `iso` | No |
| MCS certificate comparison | `iso` | `--skip-ca-check` |
| ISO URL reachability | `boot` / `live-boot` | `--skip-iso-check` |

## 1. Hostname domain (ignition · iso · boot)

If `hostname` in `nodes.csv` is an FQDN, it must belong to `cluster.domain`.
This example shows a node from a different cluster:

```text
오류: 노드 hostname 검증에 실패했습니다 (1건):
선택 pathset: baremetal-example
읽은 파일: /opt/upi-forge/configs/pathsets/baremetal-example/nodes.csv
노드 hostname의 도메인이 클러스터 도메인과 다릅니다: worker4.other.example.com (cluster.domain: mycluster.example.com) — 다른 클러스터의 nodes.csv이거나 cluster.domain 설정이 잘못됐을 수 있습니다
```

**Why it matters:** A node can pass DNS checks even if it belongs to
another cluster. Checking the domain helps prevent the wrong MCS address
and certificate from being embedded in its Ignition file.

**What to do:** Check the pathset and CSV path in the error. Verify
`--pathset` or `pathsets.active` and the entries in `nodes.csv`.
This check does not apply to short hostnames. If you override
`cluster.apiURL`, its host must still belong to `cluster.domain`.

## 2. DNS registration validation (ignition)

UPI Forge appends `cluster.domain` to short names and uses FQDNs as written.

- **Forward (A)**: each responding server must return the IP from `nodes.csv`.
  A missing record, an unexpected IP without the expected one, an error
  response such as SERVFAIL, or no responding servers causes the check to fail.
- **Reverse (PTR)**: if the server returns names for the node IP, the list
  must include the expected FQDN. UPI Forge reports missing PTR records and
  skips them. If the lookup itself fails, it warns and continues.

`ignition` queries the servers in `network.dns` directly. It does not use
the bastion's `/etc/hosts` or DNS search domains.

**What to do:** Review the errors for all nodes, correct the DNS records,
and retry. Reserve `--skip-dns-check` for test environments where DNS is
not yet available. In `network.source: copy` mode, omitting `network.dns`
automatically skips this check with a warning.

## 3. Target cluster (prepare · ignition)

Both commands compare the current `oc` server with `cluster.apiURL` and
check that the cluster responds at `/readyz`.

- `ignition` stops before creating files if the check fails.
- If the check passes, `prepare` queries the cluster version. A mismatch
  with an explicitly configured `cluster.version` stops the command.
  Otherwise, it queries the target cluster's release image and mirror settings.
- If the check fails, `prepare` can continue only when `cluster.version` is
  set. It uses the configured version and registry without applying cluster
  mirror rules.

**What to do:** Check `oc whoami --show-server`. Log in to the intended
cluster or use `UPI_FORGE_CONFIG` to select the right configuration.
See [Release images and mirrors](configuration.en.md#release-images-and-mirrors).

## 4. Existing Ignition files (iso)

Before building an ISO, UPI Forge checks that `<hostname>.ign` matches the
target node and cluster.

**Required checks**

- `/etc/hostname` matches the node name.
- The MCS address matches the current configuration.
- The file has one MCS merge entry and one CA entry, and the certificate
  data is valid.

**MCS certificate comparison**

UPI Forge compares CA fingerprints from the current MCS with those in
Ignition. This catches outdated files when a cluster is rebuilt with the
same domain but a different CA. A mismatch looks like this:

```text
오류: 기존 Ignition의 MCS CA가 현재 클러스터와 다릅니다: ... — 클러스터가 재구축되었을 수 있습니다. 기존 산출물(<hostname>.ign/.yaml/.iso)을 삭제하고 `upi-forge ignition`부터 다시 실행하세요
```

**What to do:** Move the affected node's old files out of the working
directory and regenerate them starting with `upi-forge ignition`.
If the MCS is unreachable during `iso`, `--skip-ca-check` skips only the
comparison with the live cluster. The required checks still run.

## 5. ISO URL reachability (boot · live-boot)

Before booting, UPI Forge requests the beginning of the ISO from the host
running the command (`GET` with `Range: bytes=0-1023`). HTTP 200 or 206
passes the check. This does not verify access from iDRAC itself.

If only the host running the command is blocked and you have confirmed
that iDRAC can access the ISO, skip the check with
`upi-forge boot --skip-iso-check` or `upi-forge live-boot --skip-iso-check`.

## Existing output files

- Generation stops if the corresponding `<hostname>.ign` or `<hostname>.iso`
  already exists. Move the old file out of the working directory before
  generating a replacement.
- UPI Forge reuses `<hostname>.yaml` (NMState) only when the contents match.
  Otherwise, it stops.
