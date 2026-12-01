terraform {
  required_providers {
    proxmox = {
      source  = "bpg/proxmox"
      version = "0.66.3"
    }
  }
}

resource "proxmox_virtual_environment_file" "cloud_config" {
  content_type = "snippets"
  datastore_id = var.cloudinit_datastore_id
  node_name    = var.node_name

  source_raw {
    data      = var.cloudinit_data
    file_name = var.cloudinit_file_name
  }
}

resource "proxmox_virtual_environment_vm" "this" {
  name      = var.name
  node_name = var.node_name
  vm_id     = var.vm_id
  on_boot   = var.on_boot
  tags      = var.tags
  bios      = var.bios

  operating_system {
    type = "l26"
  }

  efi_disk {
    datastore_id = var.datastore_id
    file_format  = "raw"
    type         = "4m"
  }

  agent {
    enabled = true
  }

  disk {
    datastore_id = var.datastore_id
    file_id      = var.cloud_image_file_id
    size         = var.disk_size
    interface    = "scsi0"
    iothread     = var.disk_iothread
  }

  cpu {
    architecture = "x86_64"
    cores        = var.cpu_cores
    sockets      = 1
    type         = var.cpu_type
  }

  memory {
    dedicated = var.memory
    floating  = var.memory_floating != null ? var.memory_floating : var.memory
  }

  network_device {
    bridge = "vmbr0"
  }

  initialization {
    datastore_id      = var.datastore_id
    user_data_file_id = proxmox_virtual_environment_file.cloud_config.id

    ip_config {
      ipv4 {
        address = var.ip_address
        gateway = var.gateway
      }
    }

    dns {
      servers = var.dns_servers
    }
  }

  serial_device {
    device = "socket"
  }

  keyboard_layout = "en-us"
  machine         = "q35"
  scsi_hardware   = "virtio-scsi-single"

  vga {
    memory = var.vga_memory
    type   = "virtio-gl"
  }
}
