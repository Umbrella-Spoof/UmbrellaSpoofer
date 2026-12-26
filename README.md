# UmbrellaSpoofer v2.0.5 — Go Read-Only Hardware Snapshot CLI

**UmbrellaSpoofer** (`v2.0.5`) is a read-only **Go 1.23** workstation inventory and snapshot diffing utility for auditing SMBIOS Type-1/Type-2 board metadata, storage serial summaries, volume labels, and active NIC OUI prefixes before and after hardware replacements.

<img width="1983" height="793" alt="images1" src="https://github.com/user-attachments/assets/c4e56098-a691-4f99-9170-1664511b2d88" />

## Read-Only SMBIOS, Storage Serial and NIC OUI Diffs

Capture deterministic JSON host snapshots and highlight exact field deltas after motherboard swaps, NIC upgrades, or OS migrations.

- **SMBIOS & Board Metadata**: Formats manufacturer, product name, and BIOS version cleanly for asset tracking.
- **NIC OUI Inspection**: Reads active network adapter vendor prefixes via standard Go `net.Interfaces()`.
- **Structured Diff Engine**: Compares two saved JSON snapshots field by field with zero registry or kernel mutations.


## Go Hardware Snapshot CLI and JSON Audit Reports

Build the zero-dependency Go binary (`files/cmd/umbrella-diff/`) to capture or compare workstation JSON snapshots.

### Build & Run

```bash
go build -o umbrella-diff ./cmd/umbrella-diff
./umbrella-diff --host workstation-01
```
