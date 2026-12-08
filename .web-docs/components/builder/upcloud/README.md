
Type: `upcloud`

The upcloud builder is used to generate storage templates on UpCloud.

<!-- Builder Configuration Fields -->

### Required

<!-- Code generated from the comments of the Config struct in builder/upcloud/config.go; DO NOT EDIT MANUALLY -->

- `zone` (string) - The zone in which the server and template should be created (e.g. nl-ams1).

<!-- End of code generated from the comments of the Config struct in builder/upcloud/config.go; -->


<!--
  Optional Configuration Fields

  Configuration options that are not required or have reasonable defaults
  should be listed under the optionals section. Defaults values should be
  noted in the description of the field
-->

### Optional

<!-- Code generated from the comments of the Config struct in builder/upcloud/config.go; DO NOT EDIT MANUALLY -->

- `username` (string) - The username to use when interfacing with the UpCloud API.

- `password` (string) - The password to use when interfacing with the UpCloud API.

- `token` (string) - The API token to use when interfacing with the UpCloud API. This is mutually exclusive with username and password.

- `server_plan` (string) - Server plan to use for the builder server. Defaults to `1xCPU-2GB`.

- `storage_uuid` (string) - The UUID of the storage you want to use as a template when creating the server.
  
  Optionally use `storage_name` parameter to find matching storage.
  
  Deprecated: use a `storage` block instead. Cannot be used together with `storage` blocks.

- `storage_name` (string) - The name of the storage that will be used to find the first matching storage in the list of existing templates.
  
  Note that `storage_uuid` parameter has higher priority. You should use either `storage_uuid` or `storage_name` for not strict matching (e.g "ubuntu server 24.04").
  
  Deprecated: use a `storage` block instead. Cannot be used together with `storage` blocks.

- `template_prefix` (string) - The prefix to use for the generated template title. Defaults to `custom-image`.
  You can use this option to easily differentiate between different templates.
  
  Deprecated: use the `title_prefix` option of a `storage` block instead. Cannot be used together with `storage` blocks.

- `template_name` (string) - Similarly to `template_prefix`, but this will allow you to set the full template name and not just the prefix.
  Defaults to an empty string, meaning the name will be the storage title.
  You can use this option to easily differentiate between different templates.
  It cannot be used in conjunction with the prefix setting.
  
  Deprecated: use the `title` option of a `storage` block instead. Cannot be used together with `storage` blocks.

- `template_labels` (map[string]string) - Labels to configure for the template.
  
  Deprecated: use the `labels` option of a `storage` block instead. Cannot be used together with `storage` blocks.

- `storage_size` (int) - The storage size in gigabytes. Defaults to `25`.
  Changing this value is useful if you aim to build a template for larger server configurations where the preconfigured server disk is larger than 25 GB.
  The operating system disk can also be later extended if needed. Note that Windows templates require large storage size, than default 25 Gb.
  
  Deprecated: use the `size` option of a `storage` block instead.

- `storage_tier` (string) - The storage tier to use. Available options are `maxiops`, `archive`, and `standard`. Defaults to `maxiops`.
  For most production workloads, MaxIOPS is recommended for best performance.
  
  Deprecated: use the `tier` option of a `storage` block instead.

- `storage` ([]Storage) - The storages to create or clone onto the builder server, one `storage` block per disk.
  Disks are attached in the order given, so the first block is the disk the server boots
  from. An empty boot disk has no operating system and cannot normally be used to connect
  to the server.
  
  An artifact is created for every disk of the builder server, so this also controls how
  many artifacts the build produces. Use several blocks to build artifacts for a
  multi-disk server, e.g. one whose data volume lives on a separate disk.
  
  When omitted, the deprecated `storage_uuid`/`storage_name`, `storage_size`, `storage_tier`,
  `template_name`, `template_prefix` and `template_labels` options describe the single storage to clone. They
  cannot be combined with `storage` blocks.

- `state_timeout_duration` (duration string | ex: "1h5m2s") - The amount of time to wait for resource state changes. Defaults to `20m`.

- `boot_wait` (duration string | ex: "1h5m2s") - The amount of time to wait after booting the server. Defaults to '0s'

- `clone_zones` ([]string) - The array of extra zones (locations) where created templates should be cloned. Only applies
  to the storages with the `template` artifact.
  
  Note that default `state_timeout_duration` is not enough for cloning, better to increase a value depending on storage size.

- `network_interfaces` ([]NetworkInterface) - The array of network interfaces to request during the creation of the server for building the packer image.

- `ssh_private_key_path` (string) - Path to SSH Private Key that will be used for provisioning and stored in the template.

- `ssh_public_key_path` (string) - Path to SSH Public Key that will be used for provisioning.

<!-- End of code generated from the comments of the Config struct in builder/upcloud/config.go; -->


#### Storage object (Storage)

<!-- Code generated from the comments of the Storage struct in builder/upcloud/config.go; DO NOT EDIT MANUALLY -->

- `uuid` (string) - The UUID of the storage you want to clone. Omit it to create an empty storage.

- `size` (int) - The storage size in gigabytes. Required for an empty storage; otherwise defaults to
  the size of the source storage. A cloned storage can only be grown, never shrunk.

- `tier` (string) - The storage tier to use. Available options are `maxiops`, `archive`, and `standard`.
  Defaults to `maxiops`.

- `title` (string) - The title to give the artifact created out of this disk. It cannot be used in conjunction
  with `title_prefix`.

- `title_prefix` (string) - The prefix to use for the title of the artifact created out of this disk. The title will be
  the prefix followed by a timestamp. Defaults to `packer-build` when a single storage is defined,
  and to `packer-build-diskN` otherwise, where `N` is the position of the storage.
  You can use this option to easily differentiate between different artifacts.

- `labels` (map[string]string) - Labels to configure for the artifact created out of this disk, be it a template or a
  storage.

- `artifact` (string) - What the build produces out of this disk of the builder server. Available options are
  `template`, `storage` and `none`. Defaults to `template`.
  
  A `template` is a storage of type template, ready to be used as the source of a new
  server. Templates can only be cloned within a zone. A `storage` is a detached regular
  storage, which can be cloned into any zone, at the cost of not being usable as a server
  template directly. Use `storage` when a single set of artifacts has to serve servers in
  several zones, instead of a per-zone template set built with `clone_zones`, which only
  applies to disks with the `template` artifact. With `none`, nothing is created out of
  the disk, so at least one of the disks must have another artifact.

<!-- End of code generated from the comments of the Storage struct in builder/upcloud/config.go; -->


#### Network Interfaces object (NetworkInterface)

<!-- Code generated from the comments of the NetworkInterface struct in builder/upcloud/config.go; DO NOT EDIT MANUALLY -->

- `ip_addresses` ([]IPAddress) - List of IP Addresses

- `type` (InterfaceType) - Network type (e.g. public, utility, private)

- `network` (string) - Network UUID when connecting private network

<!-- End of code generated from the comments of the NetworkInterface struct in builder/upcloud/config.go; -->


#### IP Address object (IPAddress)

<!-- Code generated from the comments of the IPAddress struct in builder/upcloud/config.go; DO NOT EDIT MANUALLY -->

- `default` (bool) - Default IP address. When set to `true` SSH communicator will connect to this IP after boot.

- `family` (string) - IP address family (IPv4 or IPv6)

- `address` (string) - IP address. Note that at the moment using floating IPs is not supported.

<!-- End of code generated from the comments of the IPAddress struct in builder/upcloud/config.go; -->



<!--
  A basic example on the usage of the builder. Multiple examples
  can be provided to highlight various build configurations.

-->
### Example Usage

Here is a sample template, which you can also find in the [example](https://github.com/UpCloudLtd/packer-plugin-upcloud/tree/main/example) directory.
It reads your UpCloud API credentials from the environment variables, creates an Ubuntu 20.04 LTS server in the `nl-ams1` region and authorizes root user to loggin with your public SSH key.

```hcl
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

variable "ssh_public_key" {
  type        = string
  description = "Path to your SSH public key file"
  default     = "~/.ssh/id_rsa.pub"
}

source "upcloud" "test" {
  username        = "${var.username}"
  password        = "${var.password}"
  zone            = "nl-ams1"
  storage_name    = "ubuntu server 24.04"
  template_prefix = "ubuntu-server"
  # uncomment to use standard tier storage
  # storage_tier = "standard"
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    inline = [
      "apt-get update",
      "apt-get upgrade -y",
      "echo '${file(var.ssh_public_key)}' | tee /root/.ssh/authorized_keys"
    ]
  }
}

```

Configuration reads your SSH public key from the default location `~/.ssh/id_rsa.pub`. You can overwrite variables using command line argumen `-var`:
```sh
$ packer build -var="ssh_public_key=/some/other/path/id_rsa.pub"
```

#### Network interfaces
This template uses `network_interfaces` to define network interfaces to be used during the creation of the server for building the packer image.
```hcl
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

variable "ssh_public_key" {
  type        = string
  description = "Path to your SSH public key file"
  default     = "~/.ssh/id_rsa.pub"
}

source "upcloud" "test" {
  username        = "${var.username}"
  password        = "${var.password}"
  zone            = "nl-ams1"
  storage_name    = "ubuntu server 24.04"
  template_prefix = "ubuntu-server"

  network_interfaces {
    ip_addresses {
      family = "IPv4"
    }
    type = "public"
  }

  network_interfaces {
    ip_addresses {
      family = "IPv4"
    }
    type = "utility"
  }
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    inline = [
      "apt-get update",
      "apt-get upgrade -y",
      "echo '${file(var.ssh_public_key)}' | tee /root/.ssh/authorized_keys"
    ]
  }
}

```

#### IPv6 network interfaces
```hcl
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

variable "ssh_public_key" {
  type        = string
  description = "Path to your SSH public key file"
  default     = "~/.ssh/id_rsa.pub"
}

source "upcloud" "test" {
  username        = "${var.username}"
  password        = "${var.password}"
  zone            = "fi-hel1"
  storage_name    = "Debian GNU/Linux 11 (Bullseye)"
  template_prefix = "debian11"
  network_interfaces {
    ip_addresses {
      family = "IPv6"
    }
    type = "public"
  }
  communicator = "ssh"

  # Use bastion host if no IPv6 connection is available
  # ssh_bastion_username         = "<bastion_username>"
  # ssh_bastion_host             = "<bastion_host>"
  # ssh_bastion_private_key_file = "<bastion_private_key_file>"
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    environment_vars = [
      "DEBIAN_FRONTEND=noninteractive",
      "APT_LISTCHANGES_FRONTEND=none",
    ]

    inline = [
      "apt-get update",
      "apt-get upgrade -y",
      "echo '${file(var.ssh_public_key)}' | tee /root/.ssh/authorized_keys",
    ]
  }
}

```

#### Private network interfaces
```hcl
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

variable "ssh_public_key" {
  type        = string
  description = "Path to your SSH public key file"
  default     = "~/.ssh/id_rsa.pub"
}

source "upcloud" "test" {
  username        = "${var.username}"
  password        = "${var.password}"
  zone            = "fi-hel1"
  storage_name    = "Debian GNU/Linux 11 (Bullseye)"
  template_prefix = "debian11"

  network_interfaces {
    ip_addresses {
      default = true
      address = "10.0.0.20"
      family  = "IPv4"
    }
    network = "<network_uuid>"
    type    = "private"
  }
  communicator = "ssh"

  # Use bastion host to get access to private network
  # ssh_bastion_username         = "<bastion_username>"
  # ssh_bastion_host             = "<bastion_host>"
  # ssh_bastion_private_key_file = "<bastion_private_key_file>"
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    environment_vars = [
      "DEBIAN_FRONTEND=noninteractive",
      "APT_LISTCHANGES_FRONTEND=none",
    ]

    inline = [
      "apt-get update",
      "apt-get upgrade -y",
      "echo '${file(var.ssh_public_key)}' | tee /root/.ssh/authorized_keys",
    ]
  }
}

```

#### Storage artifacts instead of templates
By default the build produces a storage template of every disk, which can only be cloned inside the
zone it was created in. Setting `artifact = "storage"` in a `storage` block produces a detached
regular storage of that disk instead: it can be cloned into any zone, at the cost of not being
usable as a server template directly. Use it when a single set of artifacts has to serve servers in
several zones, as an alternative to building a per-zone template set with `clone_zones`, which only
applies to the disks that produce templates.
```hcl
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
  zone     = "uk-lon1"

  # Produce a detached regular storage instead of a template, so that the same artifact can be
  # cloned into servers in any zone.
  storage {
    uuid         = "01000000-0000-4000-8000-000030060200"
    title_prefix = "ubuntu-multizone"
    artifact     = "storage"
  }
}

build {
  sources = ["source.upcloud.test"]

  provisioner "shell" {
    inline = [
      "apt-get update",
      "apt-get upgrade -y",
    ]
  }
}

```

#### Multiple storage devices
This template uses one `storage` block per disk to attach a second, empty disk to the builder
server. Omit `uuid` and specify `size` to create an empty disk rather than clone an existing one.
By default a template is created for every disk, so the build produces one template per disk; use
the `artifact` option of a `storage` block to change that. Use the `title` or `title_prefix` option
to set the title of the artifact. Note that a storage template can only be
cloned within the zone it was created in.
```hcl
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

```
