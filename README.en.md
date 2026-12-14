# UPI Forge

[한국어](README.md) | **English**

UPI Forge automates adding worker nodes to an OpenShift cluster using
User-Provisioned Infrastructure (UPI). A single executable prepares RHCOS
images, generates per-node Ignition and NMState configurations, builds
installation ISOs, and boots servers through iDRAC virtual media.

```text
prepare → ignition → iso → Bare metal: publish the ISOs, then run boot
                         → VM: mount the ISO as a virtual CD/DVD and boot
```

- **Disconnected environments**: build on a bastion without internet access.
  UPI Forge has no external Go module dependencies. The only external commands
  it uses at runtime are `oc`, `butane`, and `coreos-installer`.
- **Preflight validation**: check node domains and DNS records. Before
  building an ISO, UPI Forge checks that the existing Ignition configuration
  matches the target node and cluster.
- **VMs and bare metal**: mount the ISO manually on a VM or use Redfish
  Virtual Media on iDRAC9 or iDRAC10 to boot a bare-metal server.

> The example domain (`mycluster.example.com`) and IPs (`192.0.2.x`,
> `203.0.113.x` — documentation-reserved ranges) in this repository are all
> placeholders. Replace them to match your environment.

## Requirements

| Item | Description |
|---|---|
| Go | 1.23 or later (needed only to build) |
| `oc` | Look up and extract release images and run cluster preflight checks |
| `butane` | Required if you specify a `butane` file or configure `disk.raid` in `pathset.yaml` |
| `coreos-installer` | Extracted from the release image by `upi-forge prepare` |
| Web server | Serves ISOs to iDRAC on bare metal and the rootfs image to nodes, including VMs, in split rootfs mode |
| iDRAC | On bare metal, set `bmc.type` to `idrac10` (default) or `idrac9` |

The iDRAC10 driver has been tested on a PowerEdge R670. The iDRAC9 driver
is based on a Redfish script used on physical servers. The Go driver itself
has not yet been tested on iDRAC9 hardware. iDRAC8 and earlier versions
are not guaranteed to work.

`jq`, `openssl`, `curl`, `python3`, and the like are not required.
The runtime target is Linux (Windows/macOS are supported for build and
development only).

## Installation

Download the prebuilt Linux AMD64 archive from [Releases](../../releases)
and verify it against `SHA256SUMS`. The archive includes the executable,
sample files in `configs/`, and the Korean README. To build from source,
follow the steps below.

## Build

```bash
make
```

This runs the checks and tests and produces `bin/upi-forge`.

Targets for occasional use: `make build` (skip checks, build only),
`make dist` (executable + configs as a distributable tar.gz),
`make help` (full list).

In a disconnected environment, copy the repository and run
`go build ./cmd/upi-forge`. No module downloads are required.

## Quick start

Copy the sample `configs/` directory to `/opt/upi-forge/configs/` and set
the domain, IP addresses, and active hardware group (`pathsets.active`).
The sample selects a VM group by default. The commands below assume
`upi-forge` is on your `PATH`.

```bash
export UPI_FORGE_CONFIG=/opt/upi-forge/configs/upi-forge.yaml
upi-forge config                # Check settings without connecting to the cluster
mkdir -p /opt/upi-work
cd /opt/upi-work
upi-forge prepare
```

For a new hardware group, [verify NIC names and disk paths](docs/hardware-survey.en.md)
first. On a VM, mount the shared ISO manually. Run the following commands
**only on bare metal**. Adjust the publication directory for your web server.

> **Warning:** `live-boot` and `boot` forcibly power off running servers.
> Without a node selection, both commands target the entire active group.
> Check the targets and confirm that it is safe to interrupt service.
> Start with a single node as shown below.

```bash
upi-forge inventory
install -m 0644 coreos-x86_64.iso /var/www/html/iso/
upi-forge live-boot worker4.mycluster.example.com
```

Update `pathset.yaml` and `nics.csv` with the values you verified, then
generate the installation files for each node.

> **Data loss:** Installation wipes the disks listed in `disk.raid`.
> The Butane file enabled in the bare-metal example also wipes data disks.
> Exclude the OS disk and any disks containing data you need to keep.

```bash
upi-forge ignition
upi-forge iso
```

- **Split rootfs mode**: before booting either a VM or a bare-metal server,
  publish `coreos-x86_64-rootfs.img` at the URL printed by `iso`.
- **VM**: mount the node's ISO as a virtual CD/DVD, boot from it, and
  detach it after installation.
- **Bare metal**: publish each node's ISO at the URL printed by `iso`, then
  run `upi-forge boot`. Once installation is complete, run `upi-forge eject`.

Instead of setting the environment variable, you can pass `--config <path>`
before each subcommand.

## Documentation

| Document | Contents |
|---|---|
| [docs/getting-started.en.md](docs/getting-started.en.md) | Step-by-step installation workflow |
| [docs/configuration.en.md](docs/configuration.en.md) | Configuration file and CSV reference |
| [docs/hardware-survey.en.md](docs/hardware-survey.en.md) | Pre-install hardware survey (inventory / live-boot) |
| [docs/validation.en.md](docs/validation.en.md) | How the pre-flight validations work and how to skip them |
| [docs/troubleshooting.en.md](docs/troubleshooting.en.md) | Common errors and how to handle them |

## Command summary

| Command | Role |
|---|---|
| `upi-forge config` | Inspect the loaded configuration and computed paths |
| `upi-forge prepare` | Prepare the RHCOS ISO/coreos-installer, split out the minimal ISO and rootfs |
| `upi-forge ignition` | Generate per-node NMState YAML and Ignition |
| `upi-forge iso [--full\|--rootfs] [NODE ...]` | Generate per-node install ISOs |
| `upi-forge boot [--from HOST] [NODE ...]` | Boot the install via iDRAC Virtual Media |
| `upi-forge inventory [--from HOST] [NODE ...]` | Collect the iDRAC NIC/storage inventory |
| `upi-forge live-boot [--from HOST] [NODE ...]` | Live-boot from the shared ISO (for hardware survey) |
| `upi-forge eject [--from HOST] [NODE ...]` | Detach and clean up virtual media (use `--address IP [--bmc-type idrac9]` to target a single machine directly) |
| `upi-forge version` | Show the build version |

Run `upi-forge <command> -h` for details. To select specific nodes for a BMC
command (`boot`, `live-boot`, `eject`, or `inventory`), pass their names as
`NODE` arguments. Do not combine `--from HOST` with `NODE ...`.
See [BMC settings](docs/configuration.en.md#bmc) for shared passwords and
parallel execution.

Use the global `--debug` option, as in `upi-forge --debug boot`, to see
external commands and arguments, as well as Redfish request methods and URLs.
See [Enabling debug logging](docs/troubleshooting.en.md#enabling-debug-logging).

## Safety rules

- UPI Forge never overwrites existing Ignition files or per-node ISOs.
  It reuses NMState YAML only if the contents match.
- If a node name is an FQDN, it must belong to `cluster.domain`.
- On bare metal, hostnames in `nodes.csv` and `idracs.csv` must match
  one-to-one.
- `iso` checks the hostname and MCS address in each Ignition file. By
  default, it also compares the MCS certificate with the current cluster's.
- To prevent another boot from the ISO, UPI Forge tries to exclude the
  virtual CD/DVD from the normal boot order. If that fails, it warns and
  continues with the one-time boot. Detach the media after installation.
- UPI Forge does not store iDRAC passwords in configuration files. Enter a
  password at runtime or set `UPI_FORGE_IDRAC_PASSWORD`.

For detailed behavior, see [docs/validation.en.md](docs/validation.en.md).

## License

Apache License 2.0 — see [LICENSE](LICENSE).
