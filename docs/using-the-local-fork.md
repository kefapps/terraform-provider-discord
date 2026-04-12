# Using The Local Fork

This fork is intended to be consumed from another Terraform or OpenTofu repository before any public Registry publication.

## Prerequisites

- A local clone of this repository
- Go and Terraform/OpenTofu installed
- A Discord bot token available through `DISCORD_TOKEN`
- A target Discord server ID if you use server-scoped resources such as `discord_managed_server`, `discord_server_onboarding`, or `discord_welcome_screen`

Build the provider first:

```bash
./bin/build
```

That command produces a local binary under `dist/<os>_<arch>/` and also installs it under:

```text
~/.terraform.d/plugins/registry.terraform.io/kefjbo/discord/0.0.0-dev/<os>_<arch>/
```

## Option A: `dev_overrides`

Use this during active local iteration when you want Terraform to read the freshly built binary directly from the repo.

`~/.terraformrc` or `~/.tofurc`:

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/kefjbo/discord" = "/absolute/path/to/discord-iac-provider/dist/<os>_<arch>"
  }

  direct {}
}
```

## Option B: filesystem mirror

Use this when you want a slightly more production-like setup without a public registry.

`~/.terraformrc` or a dedicated file referenced through `TF_CLI_CONFIG_FILE`:

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/Users/<you>/.terraform.d/plugins"
    include = ["registry.terraform.io/kefjbo/discord"]
  }

  direct {
    exclude = ["registry.terraform.io/kefjbo/discord"]
  }
}
```

This matches the path populated by `./bin/build`.

## Referencing The Provider From Another Repo

In the external Terraform/OpenTofu repo:

```hcl
terraform {
  required_providers {
    discord = {
      source  = "kefjbo/discord"
      version = "0.0.0-dev"
    }
  }
}

provider "discord" {}
```

The provider reads `DISCORD_TOKEN` automatically, so a minimal local workflow is:

```bash
export DISCORD_TOKEN=your-bot-token-without-the-Bot-prefix
terraform init
terraform plan
```

## Discord-specific Notes

- `discord_server_onboarding` and `discord_welcome_screen` require a Community server.
- Community conversion itself is not reliably achievable through a bot token; enable Community manually in the Discord UI first.
- `rules_channel_id`, `public_updates_channel_id`, and `welcome_channel.channel_id` should reference text-compatible channels.
- Sandbox setup, required bot permissions, and the optional smoke acceptance command are documented in [docs/testing-acceptance.md](testing-acceptance.md).

## Recommended Starting Points

- Minimal runnable example: [examples/community-server-minimal](../examples/community-server-minimal)
- Richer example with forums, onboarding, welcome screen, and invite: [examples/community-server-with-forums-and-onboarding](../examples/community-server-with-forums-and-onboarding)
