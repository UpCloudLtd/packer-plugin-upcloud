source "upcloud" "basic" {
  zone        = "pl-waw1"
  clone_zones = ["de-fra1"]

  storage {
    uuid = "01000000-0000-4000-8000-000150020100" # Rocky Linux 9

    labels = {
      created-by  = "packer-plugin-upcloud"
      environment = "test"
    }
  }
}

build {
  sources = ["source.upcloud.basic"]
}
