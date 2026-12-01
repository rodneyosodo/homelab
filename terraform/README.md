# Terraform Playbooks

This directory contains the Terraform configuration files for my homelab.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install)

## Layout

Each VM (`bohr`, `galana`, `tana`, `turkwel`, `yala`) is a thin root module that passes its VM-specific values to the shared `modules/debian-vm` module. The provider configuration and secrets remain in each root. TLS verification is currently disabled — see [ADR 0001](../docs/adr/0001-proxmox-tls-verification.md).

## Usage

### Initialize

```bash
terraform init
```

### Plan

```bash
terraform plan
```

### Apply

```bash
terraform apply
```

### Destroy

```bash
terraform destroy
```
