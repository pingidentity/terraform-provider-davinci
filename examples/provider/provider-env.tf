terraform {
  required_providers {
    davinci = {
      source  = "pingidentity/davinci"
      version = "~> 0.7"
    }
  }
}

provider "davinci" {
}
