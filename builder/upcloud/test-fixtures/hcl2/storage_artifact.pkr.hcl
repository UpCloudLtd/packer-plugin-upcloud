source "upcloud" "storage-artifact" {
  zone = "pl-waw1"

  # Produce a template of the boot disk
  storage {
    uuid = "01000000-0000-4000-8000-000150020100" # Rocky Linux 9
  }

  # Produce a detached regular storage of an empty disk
  storage {
    size     = 10
    artifact = "storage"
  }
}

build {
  sources = ["source.upcloud.storage-artifact"]
}
