# Configuration Reference

[한국어](configuration.md) | **English**

UPI Forge uses two levels of configuration:

- `upi-forge.yaml` contains shared cluster, registry, and web server settings.
- `pathsets/<name>/` contains the disks, network settings, and node list for
  each hardware group.

An unknown key produces an error with the line number.

## Path resolution rules

Relative paths are resolved from the directory containing the configuration
file, except for `workspace.dir`. This setting is relative to the current
working directory and defaults to that directory when empty.

Keep the configuration files together (for example, in
`/opt/upi-forge/configs/`) and save generated files in a separate working
directory.

## upi-forge.yaml

```yaml
cluster:
  domain: "mycluster.example.com"   # domain of the cluster the worker joins
  apiURL: ""                        # if empty, https://api.<domain>:6443
  version: ""                       # if empty, looked up from the logged-in cluster
  mcsPort: 22623
```

| Key | Description |
|---|---|
| `cluster.domain` | Cluster domain used to validate node names and construct the MCS address |
| `cluster.apiURL` | Target API address. Its host must belong to `cluster.domain`. |
| `cluster.version` | Release version to prepare. If omitted, `prepare` queries the cluster. |
| `registry.pullSecret` | Path to the pull secret for release images. **Do not commit it to the repository.** |
| `registry.registry` | `quay.io` in connected environments or a mirror registry path such as `mirror.example.com/ocp4` in disconnected environments |
| `webServer.url`, `webServer.path` | HTTP or HTTPS server and path for publishing ISOs and the rootfs image |
| `workspace.*` | Working directory and output filenames. Use a dedicated subdirectory for `tmpDir` because `prepare` deletes its entire contents. |
| `pathsets.active` | Active hardware group. Use the global `--pathset` option to override it for one run. |
| `redfish.*` | iDRAC connection settings and wait times. Setting `tlsVerify: false` disables server certificate verification. |
| `tools.*` | Paths to external commands. Leave `coreosInstaller` empty to use the binary extracted by `prepare`. |
| `logger.debug` | Set to `true` to log external commands, arguments, and Redfish request methods and URLs. Use `--debug` to enable logging for one run. |

### Release images and mirrors

When the current `oc` server matches `cluster.apiURL` and the cluster responds,
`prepare` queries the cluster version and release image (`status.desired.image`).
If you set `cluster.version` and it differs from the reported version, the
command stops.

- Digest references use IDMS and ICSP rules. Tag references use ITMS rules.
  UPI Forge tries matching mirrors in order and skips the source registry
  when the applicable policy is `NeverContactSource`.
- If the mirror configuration loads successfully but no rule matches,
  UPI Forge keeps the original reference. This also applies to references
  that already point to a mirror.
- If UPI Forge cannot verify the cluster, it proceeds only if you set
  `cluster.version`. It uses that version and your registry settings, not
  the mirror rules of another cluster.

If mirror settings are unavailable and no rule matches, UPI Forge maps known
source images to `openshift/release-images` (release image) or
`openshift/release` (`machine-os-images`) under `registry.registry`.
Run `upi-forge --debug prepare` to see which addresses it tries.

## pathset.yaml

Each pathset describes one hardware group. All nodes in a group must have
the **same disk paths and NIC layout**. Set `name` to the directory name.

```yaml
name: "baremetal-example"
description: "bare metal / iDRAC10 / NIC bonding / NVMe RAID1"

iso:
  useRootfs: false        # default ISO mode (change per run with --full/--rootfs)

disk:
  osDisk: "/dev/disk/by-path/pci-0000:3c:00.0-nvme-1"   # measured value

butane: "baremetal-example.bu"   # optional: extra disks/RAID, etc.

network:
  source: "generate"      # generate | copy
  gateway: "192.0.2.1"
  prefixLength: 24
  dns: ["192.0.2.10", "192.0.2.11"]
  bonding: true
  bond:
    name: "bond0"
    mode: "active-backup"
    primary: "eno1np0"
    standby: "eno2np1"
    miimon: 100

bmc:
  type: "idrac10"           # defaults to idrac10 when omitted; idrac9 is also supported.
  samePassword: false       # if true, enter one shared password once
  parallel: 0               # 0 or 1: sequential; 2 or more: concurrency limit
```

| Key | Description |
|---|---|
| `disk.osDisk` | Full by-path of the OS disk. Verify the entire path, including any suffix such as `-nvme-1`, during a live boot. |
| `disk.raid` | Optional list of software RAID arrays for data disks. See [Data RAID](#diskraid-optional-data-raid). |
| `butane` | Optional path to a Butane file to merge into each node's Ignition configuration |
| `network.source` | `generate` creates static IPv4 NMState configurations from the CSV files and network settings. `copy` uses your own `network-yaml/<hostname>.yaml`. |
| `network.dns` | DNS servers used by the nodes and by `ignition` for validation. Omitting them in `copy` mode skips DNS validation. |
| `network.bonding` | Set to `true` for active-backup bonding with `bond.primary` and `bond.standby`. Otherwise, only `activeNIC` is used. |
| `bmc.type` | Management controller: `idrac10` (default) or `idrac9` |
| `bmc.samePassword` | Use one password for all target nodes. Defaults to `false`. |
| `bmc.parallel` | Maximum number of nodes to process concurrently. Runs sequentially if omitted or set to `0` or `1`. |

### BMC

`boot`, `live-boot`, `eject`, and `inventory` use the driver selected by
`bmc.type`. When targeting a single machine with `eject --address`, use
`--bmc-type` instead (default: `idrac10`).

**Hardware differences**

- The iDRAC10 driver has been tested on a PowerEdge R670. The iDRAC9 driver
  is based on a script used on physical servers, but the Go driver itself
  has not yet been tested on iDRAC9 hardware. It uses the same inventory
  paths as iDRAC10. [Verify the results with a live boot](hardware-survey.en.md).
- iDRAC9 uses the virtual media paths advertised by the controller when
  available. Unlike the iDRAC10 driver, it leaves virtual media encryption
  settings unchanged. It uses SCP Import to configure a one-time boot.
  If the job can be tracked, the driver waits for completion before powering
  on and stops on failure or timeout. See [Troubleshooting](troubleshooting.en.md)
  for firmware that does not expose the job.
- If UPI Forge cannot exclude the virtual CD/DVD from the normal boot order,
  it warns and continues with the one-time boot. Detach the media and check
  the boot order after installation.
- `redfish.powerOffWaitSeconds` limits how long UPI Forge waits for the
  server to power off. It proceeds as soon as the server reports that it is
  off, or with a warning if the time limit expires.

**Shared passwords and parallel execution**

With `bmc.samePassword: true`, UPI Forge displays all targets and operations
before prompting once for the shared password. This also applies to
sequential runs. Per-node password variables are ignored.

With `bmc.parallel` set to 2 or more, UPI Forge collects the required
passwords first, then starts up to that many nodes at a time. Each time
one finishes, the next starts. For example, with three targets and a limit
of four, all three run concurrently. A single target always runs sequentially.

During a parallel run, the console shows overall progress. Detailed output
for each node goes to `logs/<command>-<timestamp>-<unique-id>/<hostname>.log`
under the pathset directory. If a node fails, the others continue. At the
end, UPI Forge prints a command to retry only the failed nodes.

### Butane

You need the `butane` executable if you specify a `butane` file or configure
`disk.raid`. You can use both, but do not define the same disk, array name,
or mount point twice.

`ignition` merges `systemd.units` and the following lists under `storage`:
`disks`, `raid`, `filesystems`, `files`, `directories`, `links`, and `luks`.
It stops if an unsupported field such as `passwd.users` or `kernelArguments`
has a value, or if a file path such as `/etc/hostname` duplicates a path
in the template.

### disk.raid (optional: data RAID)

List the arrays and their data disks under `disk.raid`. The `upi-forge ignition`
command generates a Butane configuration and merges it into each node's
Ignition file. You do not need to write a separate Butane file.

> **Warning: installation erases all existing data on the specified disks.**
> On the target node, Ignition replaces each disk's partition table, creates
> one partition per disk, and builds the RAID array and filesystem.
> Exclude the OS disk, its partitions, and any disks with data you need to keep.
>
> UPI Forge checks the configured paths for duplicates and for the OS disk.
> It cannot tell whether different paths refer to the same physical disk.
> [Verify the disk paths on each node](hardware-survey.en.md) with a live boot.

```yaml
disk:
  osDisk: "/dev/disk/by-path/pci-0000:3c:00.0-nvme-1"   # OS disk (excluded from devices below)
  raid:
    - name: "containers"                 # md name (/dev/md/containers), unique per array
      level: "raid10"                    # raid0 | raid1 | raid5 | raid6 | raid10
      mount: "/var/lib/containers"       # /var or /etc itself, or under them
      format: "xfs"                      # optional, default xfs (xfs | ext4 | btrfs)
      devices:                           # measured by-path values, whole disks, OS disk excluded
        - "/dev/disk/by-path/pci-0000:3d:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:3e:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:3f:00.0-nvme-1"
        - "/dev/disk/by-path/pci-0000:40:00.0-nvme-1"
      # mountOptions: ["defaults", "prjquota"]  # XFS defaults for this example
      # spares: 0                        # optional, number of spare disks
      # options: ["--chunk=512"]         # optional, supported mdadm options
```

| Key | Description |
|---|---|
| `name` | Unique array name (`/dev/md/<name>`) and partition label prefix. Use up to 30 ASCII letters, digits, or `._-` characters. |
| `level` | One of `raid0`, `raid1`, `raid5`, `raid6`, or `raid10` |
| `mount` | `/var`, `/etc`, or a directory under either. Each array needs a distinct mount point. |
| `format` | Filesystem: `xfs` (default), `ext4`, or `btrfs` |
| `devices` | Whole-disk paths for the array, including spares |
| `spares` | Number of spare disks (default: `0`). `raid0` does not support spares. |
| `mountOptions` | Optional mount options. Defaults depend on the filesystem and mount point. |
| `options` | Optional list of additional `mdadm` flags |

**Disk count and paths**

The number of active disks is the total number of disks minus the spares.
`raid0` and `raid1` require at least two active disks, `raid5` requires three,
and `raid6` requires four. `raid10` requires an even number of active disks,
with a minimum of four.

List only whole disks under `/dev/` in `devices`. Do not use partition paths
such as `-partN`, `sdaN`, `nvme…pN`, or `mmcblk…pN`, or paths under
`/dev/disk/by-partlabel/` or `/dev/disk/by-partuuid/`. Never list a disk twice
within or across arrays. Use normalized paths without `./`, `../`, or `//`
for both `devices` and `mount`.

**Mount options (`mountOptions`)**

- `xfs`: if the list is empty, UPI Forge applies `["defaults", "prjquota"]`
  only to `/var`, `/var/lib`, and `/var/lib/containers`.
- `ext4`: no options are added by default. To use project quotas, enable the
  filesystem feature and specify `prjquota` in `mountOptions`.
- `btrfs`: do not specify `prjquota`. The filesystem does not support it.

**Additional options (`options`)**

Use one list entry per flag. Specify values with an equals sign, as in
`--chunk=512`. Empty values, whitespace, and path separators (`/`) are not
allowed.

| Value | Supported flags |
|---|---|
| Required | `--chunk`, `--metadata`, `--layout`, `--bitmap`, `--bitmap-chunk`, `--name`, `--consistency-policy` |
| Not allowed | `--assume-clean` |
| Optional | `--write-behind` |

Short flags, combined flags, abbreviations, and positional arguments are
not supported. Use `level`, `devices`, and `spares` instead of `--level`,
`--raid-devices`, `--spare-devices`, or their aliases.

## CSV files

All three CSV files accept a UTF-8 BOM and CRLF line endings. Headers are
optional. If present, they must use the names and order shown below. Incorrect
column counts, duplicate entries, and missing required values cause errors.

### nodes.csv — `hostname,ip`

```csv
hostname,ip
worker4.mycluster.example.com,192.0.2.111
worker5.mycluster.example.com,192.0.2.112
```

- `hostname`: use an FQDN in `cluster.domain` or a short name. UPI Forge
  appends the domain to short names only for DNS lookups. It writes the
  name exactly as entered to `/etc/hostname`.
- `ip`: the node's static IPv4 address.

### nics.csv — one NIC name per line

```csv
nic
eno1np0
eno2np1
```

List the NIC names you verified during a live boot. In `generate` mode, the
list must include `activeNIC` or both `bond.primary` and `bond.standby`.
NMState sets unused NICs on the list to `down`.

### idracs.csv — `hostname,idrac_ip,idrac_id` (bare metal only)

```csv
hostname,idrac_ip,idrac_id
worker4.mycluster.example.com,203.0.113.111,root
worker5.mycluster.example.com,203.0.113.112,root
```

- Hostnames must match those in `nodes.csv` one-to-one.
- **Do not store passwords in this file.** Enter them when prompted or use
  environment variables.
- `iso` shows bare-metal instructions when this file is present and VM
  instructions otherwise.

## Environment variables

| Variable | Purpose |
|---|---|
| `UPI_FORGE_CONFIG` | Config file path to use instead of `--config` |
| `UPI_FORGE_IDRAC_PASSWORD` | Shared password for all iDRACs |
| `UPI_FORGE_IDRAC_PASSWORD_<HOSTNAME>` | Per-node password. Takes precedence over the shared password when `bmc.samePassword: false`. Replace `.` and `-` with `_` and convert the hostname to uppercase. |
