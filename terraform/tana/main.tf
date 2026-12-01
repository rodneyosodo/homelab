module "debian_vm" {
  source = "../modules/debian-vm"

  name       = "tana"
  vm_id      = 400
  tags       = ["syncthing", "backup", "debian", "production"]
  disk_size  = 500
  cpu_cores  = 4
  cpu_type   = "x86-64-v2-AES"
  memory     = 8192
  ip_address = "192.168.100.40/24"
  vga_memory = 128

  cloudinit_file_name = "tana-cloud-init.yaml"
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
