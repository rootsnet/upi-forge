# Troubleshooting

[한국어](troubleshooting.md) | **English**

Search for the Korean message from the CLI or log file under each English
heading. For domain, DNS, and Ignition checks, see [Preflight checks](validation.en.md).

## Configuration and startup

**Missing cluster domain or unknown key**

`cluster.domain이 비어 있습니다` / `알 수 없는 설정 키입니다`

Check required values and the key on the indicated line. Run `upi-forge config`
to verify the corrected settings.

**Pathset name mismatch**

`pathset 이름이 디렉터리와 다릅니다`

The selected directory name must match `name` in `pathset.yaml`.

**Temporary directory outside the working directory**

`workspace.tmpDir가 작업 디렉터리 밖을 가리킵니다`

`prepare` deletes the entire temporary directory. Choose a dedicated
subdirectory of the working directory. Do not use symbolic links that
point outside it.

## prepare

**Required command not found**

`필수 명령을 찾을 수 없습니다`

Check that `oc` is on your `PATH` or set `tools.oc` to its executable path.

**Logged in to the wrong cluster**

`설정의 대상 클러스터와 현재 oc 로그인 대상이 다릅니다`

Compare `oc whoami --show-server` with `cluster.apiURL`. Only `prepare` can
continue without cluster mirror settings if `cluster.version` is set.
Log in to the target cluster before running `ignition`.

**Release image extraction failed**

Check `registry.pullSecret` and verify that the expected image version
is available on the mirror. In disconnected environments, compare the
addresses printed by `upi-forge --debug prepare` with your
[mirror settings](configuration.en.md#release-images-and-mirrors).

## ignition

**Cannot connect to the MCS**

`MCS에 연결할 수 없습니다`

On the bastion, check DNS resolution for `api-int` and firewall access to
the MCS port (default: TCP 22623).

**Butane rendering failed**

`Butane 렌더에 실패했습니다`

Check the `butane` executable path and version. For a custom file, run
`butane --strict <file>`. Configuring `disk.raid` also requires `butane`.
If you only use `disk.raid`, review the [RAID settings](configuration.en.md#diskraid-optional-data-raid)
rather than editing the temporary file.

**Duplicate file path**

`storage.files에 중복 path가 있습니다`

Check the Butane file and template for overlapping paths such as
`/etc/hostname`. Remove the duplicate entry.

**Existing output or conflicting NMState file**

`출력 파일이 이미 있습니다` / `기존 NMState YAML의 내용이 달라 덮어쓰지 않습니다`

`ignition` processes the entire group. Move files you want to regenerate
out of the working directory first. To regenerate files for only some
nodes, create a separate group for them. Identical NMState files can be reused.

## iso

**Missing source ISO**

`full ISO가 없습니다` / `rootfs ISO가 없습니다`

Check your working directory and ISO mode. If you used
`prepare --skip-rootfs-split`, run `iso --full` or run `prepare` again to
generate the split images.

**Missing rootfs URL**

`rootfs 분리 모드에 필요한 rootfs URL이 비어 있습니다`

Split rootfs mode requires a web server even for VMs. Check `webServer`.

**Ignition file for the wrong node**

`기존 Ignition의 hostname이 대상 노드와 다릅니다`

See [Preflight checks](validation.en.md). Verify the intended node and
cluster, set aside the old files, and start again with `ignition`.

## inventory

**Missing port resource (HTTP 404)**

`BMC가 광고한 포트 리소스가 없습니다(HTTP 404)`

Some network adapters report a link to a nonexistent port resource.
Collection continues. If a matching `EthernetInterfaces` entry exists,
UPI Forge uses it to fill in link status and speed. Some fields may remain
empty. Confirm the results with `live-boot`. Other port lookup errors
stop collection.

## boot / live-boot / eject

**Cannot access the ISO**

`ISO 파일에 접근할 수 없습니다`

Check access to the web server from both the host running UPI Forge and
iDRAC. If only the host-side check fails, see [ISO URL reachability](validation.en.md).

**Redfish login failed (HTTP 401/403)**

`Redfish 세션 생성 실패`

Check the iDRAC account, password, lockout status, and Login privilege.
For per-node password variables, uppercase the hostname and replace
`.` and `-` with `_`. With `bmc.samePassword: true`, per-node variables
are ignored.

**Session limit (HTTP 429)**

Review active sessions in the iDRAC web interface and clear unused sessions.
UPI Forge tries to close its own session on normal exit, failure, or Ctrl+C.
If cleanup cannot be confirmed, check the active sessions directly.

**Virtual media collection not found (HTTP 404, iDRAC9)**

`Virtual Media 장치 목록을 조회하지 못했습니다`

Use `--bmc-type idrac9` with `eject --address`. For CSV-based commands, check
`bmc.type` in `pathset.yaml`. The iDRAC9 driver tries the advertised path,
then `Systems`, then `Managers`. It tries another path only after a 404.

**SCP Import failure or timeout (iDRAC9)**

`원타임 Virtual CD/DVD 부트 설정(SCP Import)이 실패했습니다` / `SCP Import 작업이`

When the job can be tracked, UPI Forge waits for `Completed` and, if
reported, `PercentComplete` of 100 before powering on. If the job fails or
exceeds five minutes, UPI Forge stops without requesting power-on.

Check the job in the iDRAC Job Queue and verify the server's power state.
For HTTP 401/403, check the account's SCP Import privileges. Resolve the
issue and retry only the affected node.

**Cannot confirm the boot settings (iDRAC9)**

`부트 설정을 확인하지 못했습니다`

If the job location is missing or the job keeps returning 404 during the
initial grace period, UPI Forge checks `DellAttributes`. If authentication
fails, server errors persist, or a query times out, check permissions and
responsiveness. For slow responses, adjust `redfish.attributeWaitSeconds`.

If the attributes endpoint is missing (HTTP 404) or the values do not
change in time, UPI Forge warns and continues. Verify the ISO boot in
the iDRAC Virtual Console.

**Boot order warning**

`부트 순서 Settings 리소스가 없어`

This warning means UPI Forge could not exclude the virtual CD/DVD from
the normal boot order. It still attempts a one-time boot. After installation,
run `upi-forge eject` and check the BIOS boot order.

**Failure during sequential execution**

For a full group, resume at the failed node, for example with
`upi-forge boot --from worker5.mycluster.example.com`. If you selected
specific nodes, use the suggested command listing the remaining targets.

**Failures during parallel execution**

Other nodes continue. Review `logs/<command>-<timestamp>-<unique-id>/<hostname>.log`
under the pathset directory. Failed nodes may not be consecutive. Use the
retry command printed at the end instead of `--from`.

**Server boots back into the installer**

Check whether the ISO is still attached. Run `upi-forge eject` on bare metal
or detach the virtual CD/DVD in the hypervisor for a VM.

## After installation

**Node missing from the cluster**

Run `oc get csr` and review pending certificate signing requests.
After confirming that a request belongs to the target node, approve it
with `oc adm certificate approve <csr-name>`.

## Enabling debug logging

Place `--debug` before the subcommand or set `logger.debug: true`.
For example, `upi-forge --debug prepare` prints lines like these:

```text
debug: 실행: oc whoami
debug: 실행: oc whoami --show-server
```

The log shows external commands and arguments, Redfish request methods
and URLs, session creation and cleanup results, and any messages Butane
writes to standard error. In parallel mode, see the per-node log files.

UPI Forge does not log Redfish request bodies, session tokens, or
passwords. Check for internal hostnames and addresses before sharing logs.
