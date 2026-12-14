# Installation workflow

[한국어](getting-started.md) | **English**

Follow these steps to add worker nodes to an OpenShift cluster with UPI
Forge. Replace the sample domain and IP addresses with your own.

- Cluster domain: `mycluster.example.com`
- Node network: `192.0.2.0/24` (gateway `.1`, DNS `.10`/`.11`)
- iDRAC management network: `203.0.113.0/24`
- ISO-publishing web server: `http://192.0.2.50:8080/iso`

## 0. Prerequisites

- You must be logged in to the target cluster with `oc` on the bastion
  (`oc whoami --show-server` returns `https://api.mycluster.example.com:6443`).
- Create a DNS A record for each new node. PTR records are optional but
  must match the node's FQDN if present.
- Prepare a pull secret for the release image.
- Install `butane` on the bastion if you specify a `butane` file or configure
  `disk.raid`.

## 1. Write the configuration

After copying `configs/` to a location of your choice (e.g.
`/opt/upi-forge/configs/`):

1. `upi-forge.yaml` — fill in the cluster domain, registry, and web server
   address.
2. `pathsets/<name>/` — create a directory per hardware group (pathset).
   Nodes in the same pathset must have an **identical disk by-path and NIC
   layout**.
   - `pathset.yaml` — OS disk, optional data RAID, network, and optional Butane file
   - `nodes.csv` — `hostname,ip`
   - `nics.csv` — list of NIC names to use
   - `idracs.csv` — (bare metal only) `hostname,idrac_ip,idrac_id`
3. Select the group to work on via `pathsets.active` in `upi-forge.yaml`.
   To change it just once, use the global option `--pathset <name>`.

For field details, see [configuration.en.md](configuration.en.md).

```bash
upi-forge --config /opt/upi-forge/configs/upi-forge.yaml config
```

This confirms which cluster, pathset, and paths are used, with no outbound
connection. Subsequent examples assume the `UPI_FORGE_CONFIG` environment
variable is set.

```bash
export UPI_FORGE_CONFIG=/opt/upi-forge/configs/upi-forge.yaml
```

## 2. Prepare the image and tools — `prepare`

Run `prepare` in the directory where you want to save the generated files.

```bash
mkdir -p /opt/upi-work && cd /opt/upi-work
upi-forge prepare
```

This extracts the RHCOS full ISO and `coreos-installer` from the release
image, and splits out the minimal ISO and the rootfs image.

Generated files: `coreos-x86_64.iso`, `coreos-installer`,
`coreos-x86_64-minimal.iso`, `coreos-x86_64-rootfs.img`

- If UPI Forge can verify the target cluster, it queries the cluster version,
  release image, and mirror settings. See [Preflight checks](validation.en.md)
  for version selection and offline preparation.
- If you only need the full ISO, use `--skip-rootfs-split` to skip the split.

## 3. Verify the hardware layout

For each new group, check the NIC names and disk paths the operating system
sees. Update `pathset.yaml` and `nics.csv` with those values.

- **Bare metal**: run `inventory`, publish the shared ISO, and run `live-boot`.
  **This forcibly powers off running servers.** Check the targets first as
  described in the [hardware survey](hardware-survey.en.md).
- **VM**: use the hypervisor to mount the shared ISO (`coreos-x86_64.iso`)
  and boot from it.

## 4. Generate per-node Ignition and NMState files — `ignition`

> **Data loss:** During installation, Ignition wipes the data disks listed in
> `disk.raid`. The default Butane file in the bare-metal example also wipes
> disks. On each node, exclude the OS disk and any disks with data you need
> to keep. See [Data RAID](configuration.en.md#diskraid-optional-data-raid).

```bash
upi-forge ignition
```

For every node in the selected group's `nodes.csv`, this creates
`<hostname>.yaml` (NMState) and `<hostname>.ign` (Ignition). Before generating
these files, UPI Forge checks that:

- Fully qualified hostnames belong to the configured cluster domain.
- DNS records meet the [forward and reverse lookup requirements](validation.en.md).
- The current `oc` server matches the configured cluster.

UPI Forge reads the Machine Config Server (MCS) certificate chain from the
cluster at runtime and embeds it in Ignition without saving a separate copy.
It generates a Butane configuration for `disk.raid` and also renders and
merges any file specified by `butane`.

If a `<hostname>.ign` file already exists, the command stops without
overwriting it. To regenerate the file, move the old copy out of the
working directory first.

## 5. Generate per-node installation ISOs — `iso`

Choose one of the examples below. The command stops if a target ISO already exists.

```bash
upi-forge iso                                  # uses the pathset's iso.useRootfs
upi-forge iso --rootfs                         # rootfs-split mode for this run only
upi-forge iso --full worker4.mycluster.example.com   # a specific node only
```

This creates a per-node `<hostname>.iso`. The Ignition, NMState, and install
disk configuration are embedded in the ISO, so it installs automatically on
boot.

- **Full ISO**: boot from the installation ISO without a separate rootfs image.
- **Split rootfs**: the smaller ISO requires the node to download
  `coreos-x86_64-rootfs.img` from a web server. This also applies to VMs.

Before building each ISO, UPI Forge checks the target node, cluster
address, and certificate in the existing `<hostname>.ign` file.
See [Preflight checks](validation.en.md).

## 6. Publish and boot

In split rootfs mode, publish the rootfs image before booting **either a VM
or a bare-metal server**. The examples below use `/var/www/html/iso/` as
the web server's publication directory.

```bash
# Split rootfs mode only
install -m 0644 coreos-x86_64-rootfs.img /var/www/html/iso/
```

### Bare metal (iDRAC9 / iDRAC10)

Set `bmc.type` to match your hardware (default: `idrac10`). Publish the
per-node ISOs listed by `iso`. This example uses both nodes in the sample
bare-metal group.

> **Warning:** `boot` forcibly powers off the target servers before booting
> the installation ISOs. Without a node selection, it targets the entire
> group. Confirm that service can be interrupted and that each ISO matches
> its intended server.

```bash
install -m 0644 worker4.mycluster.example.com.iso worker5.mycluster.example.com.iso /var/www/html/iso/
upi-forge boot
```

By default, UPI Forge processes nodes sequentially and prompts for each
iDRAC password. Configure `bmc.samePassword` and `bmc.parallel` independently
for [shared passwords and parallel execution](configuration.en.md#bmc).

If a sequential run over the full group fails, resume with `--from <hostname>`.
If you selected nodes explicitly, the retry command lists the remaining
targets. A parallel run lists only failed nodes. Resolve the error, then
run the command shown on screen.

### VM

If `idracs.csv` is absent, `iso` prints instructions for VMs. In the
hypervisor, mount the node's ISO as a virtual CD/DVD and boot from it.

## 7. After installation

On bare metal, run `upi-forge eject`. To target one iDRAC9 server without
a CSV file, use `upi-forge eject --address 203.0.113.21 --bmc-type idrac9`.
For a VM, detach the virtual CD/DVD in the hypervisor.

Review the new node's certificate signing requests (CSRs) and approve
the requests that belong to that node.

```bash
oc get csr
oc adm certificate approve <csr-name>
oc get nodes
```

## Automation tips

- In environments where entering the iDRAC password interactively is
  difficult, use environment variables: shared `UPI_FORGE_IDRAC_PASSWORD`, or
  per-node `UPI_FORGE_IDRAC_PASSWORD_<HOSTNAME>` (replace `.` and `-` in the
  hostname with `_`, in uppercase: `worker4.mycluster.example.com` →
  `UPI_FORGE_IDRAC_PASSWORD_WORKER4_MYCLUSTER_EXAMPLE_COM`).
- When managing several clusters, keep their configurations in separate
  directories and use `UPI_FORGE_CONFIG` to select the target configuration.
