# Discord Terraform Provider

Fork Kefjbo de [Lucky3028/terraform-provider-discord](https://github.com/Lucky3028/terraform-provider-discord), lui-meme issu de [Chaotic-Logic/terraform-provider-discord](https://github.com/Chaotic-Logic/terraform-provider-discord).

Ce depot conserve la licence GPL de l'upstream et sert de base de travail pour deux livraisons successives :

- niveau 1 : couvrir le besoin Discord beta Ansyo
- niveau 2 : durcir un fork open-source credible sans publication immediate

La source de verite du chantier reste [docs/plans/2026-04-12-discord-provider-fork.md](docs/plans/2026-04-12-discord-provider-fork.md).

## Resources

Core surfaces:

- `discord_category_channel`
- `discord_channel_permission`
- `discord_forum_channel`
- `discord_invite`
- `discord_managed_server`
- `discord_member_roles`
- `discord_message`
- `discord_news_channel`
- `discord_role`
- `discord_role_everyone`
- `discord_server`
- `discord_system_channel`
- `discord_text_channel`
- `discord_voice_channel`
- `discord_webhook`

Experimental Community surfaces:

- `discord_server_onboarding`
- `discord_welcome_screen`

## Data Sources

- `discord_color`
- `discord_local_image`
- `discord_member`
- `discord_permission`
- `discord_role`
- `discord_server`
- `discord_system_channel`

## Local Development

Le fork est prevu pour etre consomme localement via `dev_overrides`, sans publication Registry.

1. Construire le provider :

```bash
./bin/build
```

2. Ajouter un override dans `~/.terraformrc` ou `~/.tofurc` :

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/kefjbo/discord" = "/absolute/path/to/discord-iac-provider/dist/<os>_<arch>"
  }

  direct {}
}
```

Le script `./bin/build` installe aussi automatiquement le binaire local sous `~/.terraform.d/plugins/registry.terraform.io/kefjbo/discord/0.0.0-dev/<os>_<arch>/`.

Le guide complet pour consommer ce fork depuis un autre repo est dans [docs/using-the-local-fork.md](docs/using-the-local-fork.md).

3. Utiliser ensuite le provider dans un blueprint Terraform/OpenTofu :

```hcl
terraform {
  required_providers {
    discord = {
      source  = "kefjbo/discord"
      version = "0.0.0-dev"
    }
  }
}
```

## Acceptance Sandbox

Les prerequis de sandbox, les variables d'environnement et les permissions bot attendues sont documentes dans [docs/testing-acceptance.md](docs/testing-acceptance.md).

Les tests existants reposent sur :

- `DISCORD_TOKEN`
- `DISCORD_TEST_SERVER_ID`
- `TF_ACC=1` pour executer les tests d'acceptance Terraform

## End-to-end Examples

- `examples/community-server-minimal`
- `examples/community-server-with-forums-and-onboarding`

## Release

Le workflow de release upstream est conserve dans [`.github/workflows/release.yml`](.github/workflows/release.yml). Aucun processus de publication n'est active pour cette phase de fork local.

Le point de sortie L2 et la decision go/no-go pour une diffusion publique ulterieure sont documentes dans [docs/public-readiness-assessment.md](docs/public-readiness-assessment.md).
