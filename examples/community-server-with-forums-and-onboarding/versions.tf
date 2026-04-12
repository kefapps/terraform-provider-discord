terraform {
  required_version = ">= 1.6.0"

  required_providers {
    discord = {
      source  = "kefjbo/discord"
      version = "0.0.0-dev"
    }
  }
}
