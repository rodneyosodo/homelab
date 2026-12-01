module "debian_vm" {
  source = "../modules/debian-vm"

  name            = "bohr"
  vm_id           = 300
  tags            = ["docker", "debian", "production"]
  disk_size       = 600
  datastore_id    = "local-btrfs" // yatta no longer exists on odin
  disk_iothread   = true          // set on the live VM
  memory_floating = 0             // ballooning disabled on the live VM
  cpu_cores       = 8
  cpu_type        = "host" // https://github.com/rustfs/rustfs/issues/968
  memory          = 20480
  ip_address      = "192.168.100.32/24"
  vga_memory      = 512

  cloudinit_file_name = "cloud-init.yaml"
  cloudinit_data = templatefile("${path.module}/cloudinit.tfpl", {
    username           = var.vm_username
    vm_username_gecos  = var.vm_username_gecos
    password           = var.vm_password
    hostname           = var.vm_hostname
    fqdn               = var.vm_fqdn
    tailscale_auth_key = var.tailscale_auth_key
  })
}

variable "vm_username" {
  type        = string
  description = "VM username"
}

variable "vm_password" {
  type        = string
  description = "VM password for the user"
}

variable "vm_username_gecos" {
  type        = string
  description = "VM username gecos"
}

variable "vm_hostname" {
  type        = string
  description = "VM hostname"
}

variable "vm_fqdn" {
  type        = string
  description = "VM fqdn"
}

variable "tailscale_auth_key" {
  type        = string
  description = "Tailscale auth key"
}
