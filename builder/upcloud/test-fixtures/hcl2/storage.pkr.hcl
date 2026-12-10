source "upcloud" "storage" {
  zone = "pl-waw1"

  # Clone a storage from public template
  storage {
    uuid = "01000000-0000-4000-8000-000150020100" # Rocky Linux 9
  }

  # Create an empty storage
  storage {
    size = 10
    tier = "standard"
  }
}

build {
  sources = ["source.upcloud.storage"]
}
