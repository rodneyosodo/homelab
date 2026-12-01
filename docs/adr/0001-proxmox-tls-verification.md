# ADR 0001: Proxmox TLS verification disabled during provisioning

- **Status:** accepted as current state, to be revisited
- **Date:** 2026-11-30

## Context

All five Terraform roots configure the `bpg/proxmox` provider with `insecure = true`. The Proxmox API lives on the private LAN and presents a certificate Terraform does not trust by default; disabling verification keeps `terraform apply` working without distributing a CA certificate to every machine that provisions a VM.

## Decision

Keep `insecure = true` for now, but call it out explicitly inline in every `provider.tf` and record the risk here. This is a known trade-off, not a permanent design goal.

## Consequences

- The Proxmox credentials (`proxmox_username` / `proxmox_password`) are sent over a TLS connection whose peer is not authenticated. An attacker able to intercept traffic to the Proxmox endpoint could capture those credentials or tamper with provisioning responses.
- Terraform plans and applies are unaffected, so the homelab keeps working without extra certificate setup.

## Exit criteria

1. Provision a trusted certificate for the Proxmox API and make it available to the machine running Terraform (following the provider's certificate configuration options).
2. Change `insecure = true` to `insecure = false` in `terraform/{bohr,galana,tana,turkwel,yala}/provider.tf`.
3. Run `terraform plan` in all five roots and confirm no diff; then mark this ADR superseded.
