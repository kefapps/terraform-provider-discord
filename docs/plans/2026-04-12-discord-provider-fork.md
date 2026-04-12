# Discord Provider Fork Specification

> Date: 2026-04-12
> Repo de ce document: `discord-iac-provider`
> Source de verite produit: projet Linear `Discord IaC Provider` dans la team `Kefjbo`
> Projet Linear: `https://linear.app/kefjbo/project/discord-iac-provider-fbb49111e2bf`
> Ticket spec/backlog: `KEF-26`
> Parents: `KEF-24` niveau 1, `KEF-25` niveau 2
> Etat verifie sur le provider upstream: `Lucky3028/terraform-provider-discord` clone local du 2026-04-12, dernier commit observe `2026-04-09`

## Objectif

Produire un fork exploitable du provider Terraform Discord communautaire avec deux niveaux de livraison:

- `niveau 1 - Ansyo seulement`: couvrir integralement le besoin du futur serveur Discord beta Ansyo
- `niveau 2 - fork open-source credible`: completer et durcir le fork pour en faire un provider credible a maintenir, sans publication immediate

Le chantier est explicitement un `fork GPL assume` de l'existant. Il ne s'agit pas d'une reimplementation propre.

## Etat actuel verifie

### Surfaces deja presentes upstream

Le provider upstream expose deja:

- `discord_managed_server`
- `discord_system_channel`
- `discord_server_onboarding`
- `discord_forum_channel`
- `discord_text_channel`
- `discord_news_channel`
- `discord_voice_channel`
- `discord_role`
- `discord_role_everyone`
- `discord_channel_permission`
- `discord_invite`
- `discord_message`

Le provider upstream dispose aussi d'une base credible:

- environ `5.5k` lignes Go dans `discord/`
- `20` tests d'acceptance
- CI, release GitHub Actions et generation de docs deja en place

### Gaps verifies

Les trous confirmes pour notre besoin:

- `discord_managed_server` ne couvre pas encore les champs Community utiles
- `discord_forum_channel` est trop minimal pour des forums realistes
- aucune ressource `discord_welcome_screen`
- docs upstream sous-documentent certaines ressources effectivement implementees

### Primitives Discord confirmees cote SDK

Le module `discordgo v0.29.0` expose deja:

- `RulesChannelID`
- `PublicUpdatesChannelID`
- `ForumTag`
- `ForumDefaultReaction`
- `DefaultSortOrder`
- `DefaultForumLayout`
- `GuildOnboarding`

Conclusion:

- le niveau 1 est surtout un chantier `provider + tests + blueprint`
- le niveau 2 reste faisable sans blocage SDK majeur
- la `welcome screen` devra probablement etre implementee via un helper REST local dans le fork, plutot qu'en s'appuyant sur un helper haut niveau deja present dans `discordgo`

## Repositories cibles

### Repo 1: fork provider

Repo cible:

- `kefjbo/terraform-provider-discord`

Base:

- fork explicite de `Lucky3028/terraform-provider-discord`
- licence GPL conservee
- attribution upstream visible dans `README.md`

### Repo 2: repo consommateur Ansyo

Repo cible:

- `ansyo`

Zone de travail:

- `infra/discord/`

Ce repo ne doit pas contenir le code du provider. Il doit seulement contenir:

- le blueprint Terraform/OpenTofu
- la documentation operatoire
- les conventions de consommation du fork

## Niveau 1 - Ansyo seulement

Parent Linear: `KEF-24`

But:

- rendre le fork capable de gerer integralement le serveur Discord beta Ansyo
- ne pas viser de generalisation au-dela de ce dont Ansyo a besoin immediatement
- ne pas publier le provider

### Non-goals du niveau 1

- pas de ressource `discord_welcome_screen`
- pas de publication Terraform Registry
- pas de reimplementation du provider
- pas de creation automatique du vrai serveur beta depuis Terraform

Le serveur beta Ansyo sera cree une fois manuellement dans Discord, puis gere via `discord_managed_server` en mode `managed`

### File layout impose dans le fork provider

Fichiers a modifier ou creer:

- `discord/resource_discord_server.go`
- `discord/resource_discord_forum_channel.go`
- `discord/resource_discord_channel.go`
- `discord/resource_discord_server_test.go`
- `discord/resource_discord_forum_channel_test.go`
- `docs/resources/managed_server.md`
- `docs/resources/forum_channel.md`
- `examples/resources/discord_managed_server/resource.tf`
- `examples/resources/discord_forum_channel/resource.tf`
- `README.md`

### Extension imposee de `discord_managed_server`

Schema a ajouter:

- `description` `TypeString` optional
- `preferred_locale` `TypeString` optional
- `rules_channel_id` `TypeString` optional
- `public_updates_channel_id` `TypeString` optional
- `premium_progress_bar_enabled` `TypeBool` optional
- `community_enabled` `TypeBool` optional

Semantique imposee:

- `community_enabled=true` doit ajouter `COMMUNITY` aux features du serveur
- le provider ne doit jamais ecraser brutalement la liste de features existantes
- `community_enabled=false` ou absent ne doit pas tenter de desactiver Community
- si `community_enabled=true`, alors `rules_channel_id` et `public_updates_channel_id` deviennent obligatoires au moment de l'apply
- les champs Community doivent etre ecrits via `discordgo.GuildParams`
- `rules_channel_id` et `public_updates_channel_id` doivent etre relus depuis l'etat distant

Decision d'implementation:

- garder `discord_managed_server` comme ressource cible
- etendre le mapping `schema -> GuildParams`
- lors d'un update, lire d'abord l'etat courant du guild, merger les features existantes avec `COMMUNITY`, puis envoyer le patch

### Extension imposee de `discord_forum_channel`

Schema a ajouter:

- `available_tag` block repete avec:
  - `name`
  - `moderated`
  - `emoji_id`
  - `emoji_name`
- `default_reaction_emoji` block unique avec:
  - `emoji_id`
  - `emoji_name`
- `default_sort_order`
- `default_forum_layout`
- `rate_limit_per_user`

Semantique imposee:

- les tags doivent etre conserves en lecture et en import
- la reaction par defaut doit accepter emoji unicode ou custom emoji
- l'update doit rester idempotent

Decision d'implementation:

- ne pas laisser `forum_channel` passer par un CRUD generique minimaliste si cela complique trop le code
- si necessaire, introduire un chemin `create/update` specifique au forum channel au lieu de surcharger encore le helper generique

### Tests imposes niveau 1

Unit tests:

- mapping `discord_managed_server` -> `discordgo.GuildParams`
- merge de `COMMUNITY` dans les features
- mapping `discord_forum_channel` -> create/edit payloads forum

Acceptance tests:

- `discord_managed_server` avec `community_enabled`, `rules_channel_id`, `public_updates_channel_id`, `description`, `preferred_locale`
- `discord_forum_channel` avec tags, reaction par defaut, sort order et layout

Convention acceptance:

- reutiliser le pattern upstream base sur `DISCORD_TEST_SERVER_ID`
- documenter les prerequis exacts du bot de test

### File layout impose dans Ansyo

Creer:

- `infra/discord/README.md`
- `infra/discord/provider.tf`
- `infra/discord/server-beta/versions.tf`
- `infra/discord/server-beta/providers.tf`
- `infra/discord/server-beta/variables.tf`
- `infra/discord/server-beta/roles.tf`
- `infra/discord/server-beta/channels.tf`
- `infra/discord/server-beta/permissions.tf`
- `infra/discord/server-beta/onboarding.tf`
- `infra/discord/server-beta/invite.tf`
- `infra/discord/server-beta/messages.tf`
- `infra/discord/server-beta/outputs.tf`
- `infra/discord/server-beta/terraform.tfvars.example`

Ne pas creer:

- aucun secret en dur
- aucun `server` resource creant le vrai serveur beta

### Consumption model impose pour Ansyo

Le blueprint Ansyo doit consommer le fork via `dev_overrides` Terraform/OpenTofu pendant cette phase.

Le document `infra/discord/README.md` doit expliquer:

- comment builder localement le provider fork
- comment configurer `dev_overrides`
- comment lancer `init`, `validate`, `plan`, `apply`
- comment importer un serveur existant avant le premier apply

### Desired state impose pour le serveur beta Ansyo

#### Roles

Roles geres:

- `@everyone`
- `moderator`
- `core-team`

Contraintes:

- `@everyone` ne peut pas ecrire dans les canaux read-only
- `moderator` et `core-team` peuvent publier dans les canaux read-only
- `core-team` est au-dessus de `moderator`

#### Categories et canaux

Category `infos`:

- `regles-et-bienvenue` (text, read-only)
- `annonces-beta` (news, read-only)
- `incident-status` (text, read-only)
- `release-notes-privees` (text, read-only)

Category `feedback`:

- `bugs-beta` (forum)
- `idees-produit` (forum)

Category `support`:

- `aide-utilisation` (text)

Category `moderation`:

- `moderator-updates` (text, prive)

#### Community bindings

- `rules_channel_id` -> `regles-et-bienvenue`
- `public_updates_channel_id` -> `moderator-updates`
- `system_channel_id` via `discord_system_channel` -> `moderator-updates`
- `system_channel_flags` -> supprimer au minimum les notifications inutiles de setup et les messages de bruit communautaire

#### Forum tags par defaut

`bugs-beta`:

- `bloquant`
- `haut-impact`
- `ux`
- `performance`

`idees-produit`:

- `workflow`
- `ux`
- `amelioration`
- `insight`

#### Onboarding

Default channels:

- `regles-et-bienvenue`
- `annonces-beta`

Prompt 1:

- titre `Que veux-tu faire ici ?`
- options:
  - `Signaler un bug` -> `bugs-beta`
  - `Proposer une idee` -> `idees-produit`
  - `Poser une question` -> `aide-utilisation`

Prompt 2:

- titre `Quels contenus veux-tu suivre ?`
- options:
  - `Mises a jour produit` -> `release-notes-privees`
  - `Incidents et disponibilite` -> `incident-status`

Aucun role automatique n'est requis dans l'onboarding Ansyo niveau 1.

#### Invite publique

Une ressource `discord_invite` doit cibler un canal public stable:

- canal cible: `regles-et-bienvenue`
- `max_age = 0`
- `max_uses = 0`
- `temporary = false`
- `unique = false`

#### Messages de bootstrap

Le blueprint doit permettre au minimum ces messages epingles:

- message de bienvenue et usage des canaux dans `regles-et-bienvenue`
- mode d'emploi forum dans `bugs-beta`
- mode d'emploi forum dans `idees-produit`

### Verification imposee niveau 1

Dans le fork provider:

- `go test ./...`
- generation docs sans diff residuel

Dans Ansyo:

- `tofu fmt -check infra/discord`
- `tofu init`
- `tofu validate`
- `tofu plan`

Validation reelle:

- apply sur serveur sandbox
- second plan strictement vide
- import d'au moins une ressource avant apply pour verifier la reprise d'un serveur existant

## Niveau 2 - fork open-source credible

Parent Linear: `KEF-25`

But:

- transformer le fork en provider credible pour un tiers
- completer les surfaces Community majeures manquantes
- durcir docs, import, drift et CI

### Non-goals du niveau 2

- pas de publication immediate Terraform Registry
- pas de migration hors GPL
- pas de rebase strategique vers Terraform Plugin Framework

Le niveau 2 reste sur `terraform-plugin-sdk/v2`.

### Nouvelle ressource `discord_welcome_screen`

Fichiers a creer:

- `discord/resource_discord_welcome_screen.go`
- `discord/resource_discord_welcome_screen_test.go`
- `docs/resources/welcome_screen.md`
- `examples/resources/discord_welcome_screen/resource.tf`

Schema impose:

- `server_id`
- `enabled`
- `description`
- `welcome_channel` block repete avec:
  - `channel_id`
  - `description`
  - `emoji_id`
  - `emoji_name`

Decision d'implementation:

- ne pas attendre un helper upstream `discordgo`
- implementer un helper REST local dans le fork pour:
  - `GET /guilds/{guild.id}/welcome-screen`
  - `PATCH /guilds/{guild.id}/welcome-screen`

### Validations croisees a ajouter

- `community_enabled=true` exige `rules_channel_id` et `public_updates_channel_id`
- `discord_welcome_screen.enabled=true` exige que le serveur soit Community
- les canaux references par `rules_channel_id`, `public_updates_channel_id` et `welcome_channel.channel_id` doivent etre des canaux texte compatibles
- les tags de forum doivent refuser les configurations vides ou incoherentes

### Drift et import a durcir

- toute nouvelle surface doit etre lisible en `Read`
- toute nouvelle surface doit etre importable
- les ressources ne doivent pas produire de drift permanent apres import + plan

### Docs et examples imposes

README du fork:

- liste exacte des ressources reelles
- distinction claire entre surfaces stables et experimentales
- note GPL + upstream

Examples a ajouter:

- `community-server-minimal`
- `community-server-with-forums-and-onboarding`

CI a durcir:

- build
- unit tests
- docs generation
- chemin clair pour acceptance optionnelles

## Tracking Linear impose

### Projet

- projet: `Discord IaC Provider`

### Milestones

- `L1 Fork bootstrap`
- `L1 Ansyo MVP`
- `L1 Ansyo validation`
- `L2 Surface completion`
- `L2 Hardening and docs`

### Tickets deja crees

Meta:

- `KEF-26` specification et backlog

Parents:

- `KEF-24` niveau 1
- `KEF-25` niveau 2

L1 fork bootstrap:

- `KEF-27`
- `KEF-28`
- `KEF-29`

L1 Ansyo MVP:

- `KEF-30`
- `KEF-31`
- `KEF-32`
- `KEF-33`
- `KEF-34`

L1 Ansyo validation:

- `KEF-35`
- `KEF-36`
- `KEF-37`

L2 surface completion:

- `KEF-38`
- `KEF-39`
- `KEF-40`
- `KEF-41`

L2 hardening and docs:

- `KEF-42`
- `KEF-43`
- `KEF-44`
- `KEF-45`

### Regle de suivi inter-repos

La source de verite produit reste `Kefjbo`.

Si une implementation future modifie le repo `ansyo` avec commit/PR:

- ouvrir un ticket-pont `ANS-*`
- referencer le `KEF-*` source dans le ticket et dans la PR
- garder le pilotage produit dans le projet `Discord IaC Provider`

## Definition of done

### Niveau 1 done

- fork cree et documente
- provider etendu pour les surfaces Ansyo requises
- tests L1 verts
- blueprint `infra/discord/server-beta` present dans Ansyo
- validation reelle sur serveur sandbox effectuee
- second plan vide apres apply

### Niveau 2 done

- `discord_welcome_screen` implementee
- validations Community durcies
- import/drift credibles
- examples complets presents
- README et docs coherents
- CI durcie

## Assumptions verrouillees

- repo fork: `kefjbo/terraform-provider-discord`
- licence: GPL conservee
- pas de publication publique immediate
- serveur beta Ansyo cree une fois manuellement, puis gere par Terraform
- consommation initiale via `dev_overrides`
- pas de role membre custom au niveau 1
- pas de `welcome_screen` au niveau 1
