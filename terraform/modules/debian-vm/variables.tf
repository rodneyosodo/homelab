variable "name" {
  type        = string
  description = "VM name in Proxmox"
}

variable "vm_id" {
  type        = number
  description = "Proxmox VM ID"
}

variable "tags" {
  type        = list(string)
  description = "Proxmox tags for the VM"
}

variable "disk_size" {
  type        = number
  description = "Root disk size in GB"
}

variable "cpu_cores" {
  type        = number
  description = "Number of CPU cores"
}

variable "cpu_type" {
  type        = string
  description = "Proxmox CPU type"
}

variable "memory" {
  type        = number
  description = "Dedicated and floating memory in MB"
}

variable "ip_address" {
  type        = string
  description = "Static IPv4 address with CIDR"
}

variable "vga_memory" {
  type        = number
  description = "VGA memory in MB"
}

variable "cloudinit_data" {
  type        = string
  description = "Rendered cloud-init user data"
}

variable "cloudinit_file_name" {
  type        = string
  description = "Name of the cloud-init snippet in Proxmox"
}

variable "node_name" {
  type        = string
  description = "Proxmox node that hosts the VM"
  default     = "odin"
}

variable "datastore_id" {
  type        = string
  description = "Datastore for disks and the VM EFI disk"
  default     = "yatta"
}

variable "cloudinit_datastore_id" {
  type        = string
  description = "Datastore that holds the cloud-init snippet"
  default     = "local-btrfs"
}

variable "cloud_image_file_id" {
  type        = string
  description = "Cloud image used for the root disk"
  default     = "local-btrfs:iso/debian-12-generic-amd64.img"
}

variable "disk_iothread" {
  type        = bool
  description = "Enable an IO thread for the root disk"
  default     = false
}

variable "memory_floating" {
  type        = number
  description = "Balloon/minimum memory; null means use var.memory"
  default     = null
  nullable    = true
}

variable "gateway" {
  type        = string
  description = "IPv4 gateway"
  default     = "192.168.100.1"
}

variable "dns_servers" {
  type        = list(string)
  description = "DNS servers passed to cloud-init"
  default     = ["1.1.1.1", "8.8.8.8", "100.100.100.100"]
}

variable "on_boot" {
  type        = bool
  description = "Start the VM when the host boots"
  default     = true
}

variable "bios" {
  type    = string
  default = "ovmf"
}
