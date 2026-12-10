packer {
  required_plugins {
    upcloud = {
      version = ">=v1.0.0"
      source  = "github.com/UpCloudLtd/upcloud"
    }
  }
}

variable "username" {
  type        = string
  description = "UpCloud API username"
  default     = "${env("UPCLOUD_USERNAME")}"
}

variable "password" {
  type        = string
  description = "UpCloud API password"
  default     = "${env("UPCLOUD_PASSWORD")}"
  sensitive   = true
}

source "upcloud" "test" {
  username = "${var.username}"
  password = "${var.password}"
  zone     = "nl-ams1"

  # The server boots from the first storage. The build produces a template of it, titled
  # "multi-disk-server-<timestamp>".
  storage {
    uuid         = "01000000-0000-4000-8000-000000000000"
    size         = 25
    title_prefix = "multi-disk-server"
  }

  # A second, empty 50 GB disk. A template titled "multi-disk-server-data" is created of it, too.
  storage {
    size  = 50
    title = "multi-disk-server-data"
  }
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    inline = [
      "lsblk",
    ]
  }
}
