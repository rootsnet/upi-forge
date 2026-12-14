# Pre-install Hardware Survey

[한국어](hardware-survey.md) | **English**

Before finalizing a new hardware group, verify the **NIC names and disk paths
the operating system sees**. These can differ from the names in the firmware
interface or hardware documentation.

Boot the shared ISO (`coreos-x86_64.iso`) created by `prepare`. You do not
need per-node Ignition files or installation ISOs. Until you confirm the
hardware, use valid placeholders for `disk.osDisk` and NIC names.

## Bare metal (iDRAC9 / iDRAC10)

Specify the hardware generation with the pathset's `bmc.type` (defaults to
`idrac10` when omitted). iDRAC9 inventory uses the same query path as
iDRAC10, so the results are for reference until confirmed by a `live-boot`
survey.

### 1. inventory — collect iDRAC reference information

```bash
upi-forge inventory
```

This saves the NIC information (MAC addresses, link status, and speed) and
storage information (controllers and PCI addresses) reported by iDRAC. It
does not change the server's power state or settings.

Output: `<pathset>/inventory/<hostname>/nic-inventory.{yaml,json}`,
`storage-inventory.{yaml,json}`

Both documents include a schema version (`schema_version` / `SchemaVersion`).
The storage inventory keys use vendor-neutral names (`BmcAddress`,
`SlotType`, `ControllerId`).

On some systems, iDRAC returns a link to a port resource that does not
exist (HTTP 404). Collection continues. When possible, UPI Forge fills in
link status and speed from `EthernetInterfaces`. Some fields may remain
empty. See [Inventory warnings](troubleshooting.en.md#inventory).

The storage inventory can only **estimate disk paths** from the PCI
address. The kernel adds suffixes such as `-nvme-1`. Always confirm the
full path with a live boot.

### 2. live-boot — verify NIC names and disk paths

> **Warning:** `live-boot` forcibly powers off running servers. Without a
> node selection, it targets the entire group. Confirm that it is safe to
> interrupt service and start with one node.

Publish the shared ISO on your web server. Adjust the directory and node
name for your environment.

```bash
install -m 0644 coreos-x86_64.iso /var/www/html/iso/
upi-forge live-boot worker4.mycluster.example.com
```

To select a different group, use `upi-forge --pathset <name> live-boot <node>`.
Run the following commands in the iDRAC Virtual Console. You can also run
them in emergency mode.

```bash
ip -br link                 # NIC names and link state
ls -l /sys/class/net/       # NIC ↔ PCI address mapping
ls -l /dev/disk/by-path/    # OS disk and disks used by RAID or Butane
```

Match the MAC addresses against the inventory to identify each physical port.

### 3. Update the configuration

Update `disk.osDisk` and either `network.activeNIC` or `network.bond` in
`pathset.yaml`, then update `nics.csv`. For RAID, verify on each node that
none of the disks listed in `disk.raid` or the Butane file is the OS disk.
Move nodes with different layouts into separate groups before running `ignition`.

## VM

`live-boot` requires iDRAC. For a VM, mount the shared ISO as a virtual
CD/DVD in the hypervisor, boot the VM, and run the same commands. If the
VMs share a template, confirm that their disk and NIC layouts also match.

## Full sequence summary

```text
prepare → Bare metal: inventory → publish shared ISO → live-boot
        → VM: mount the shared ISO and boot

Verify hardware → update pathset.yaml and nics.csv → ignition → iso → boot for installation
```
