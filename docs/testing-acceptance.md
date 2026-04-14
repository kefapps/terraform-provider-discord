# Acceptance Sandbox

Le fork s'appuie sur la convention upstream `DISCORD_TOKEN` + `DISCORD_TEST_SERVER_ID` pour les tests d'acceptance Terraform.

## Variables d'environnement

- `TF_ACC=1`
- `DISCORD_TOKEN=<bot token sans prefixe Bot >`
- `DISCORD_TEST_SERVER_ID=<guild id sandbox>`

Variables additionnelles selon les tests :

- `DISCORD_TEST_CHANNEL_ID=<channel id existant pour invite/message/webhook>`
- `DISCORD_TEST_PINNED_CHANNEL_ID=<channel id existant ou le bot peut aussi pin/unpin des messages>`
- `DISCORD_TEST_ROLE_ID=<role id existant pour data source/channel permission>`
- `DISCORD_TEST_ROLE_NAME=<role name existant pour data source role>`
- `DISCORD_TEST_USER_ID=<user id existant pour data source member>`
- `DISCORD_TEST_USERNAME=<username existant pour data source member>`

## Sandbox recommandee

- Creer un serveur Discord dedie aux tests d'acceptance.
- Inviter le bot de test avant le premier run.
- `discord_managed_server.community_enabled` peut reussir via bot token sur une sandbox reelle, a condition que le bot puisse gerer la guild et que `rules_channel_id` / `public_updates_channel_id` pointent deja vers des channels valides.
- Pour `discord_server_onboarding` et `discord_welcome_screen`, garde une sandbox deja activee en Community avant les tests. Ces scenarios ne font pas eux-memes le bootstrap Community.
- Reserver quelques salons texte ou announcement (`news`) jetables pour les liaisons Community (`rules_channel_id`, `public_updates_channel_id`) si le scenario de test ne les cree pas lui-meme.
- Monter le role du bot au-dessus des roles que les tests peuvent creer ou reordonner, sinon les scenarios `discord_role` echouent avec `Missing Permissions`.
- Le scenario `discord_server_onboarding` suppose deja un serveur Community et cree lui-meme les 7 default channels requis par Discord. Parmi eux, au moins 5 doivent laisser `@everyone` ecrire.

## Scopes et permissions bot

Scopes minimums recommandes :

- `bot`

Permissions bot observees comme necessaires pour les surfaces actuellement testees :

- `View Channels`
- `Manage Channels`
- `Manage Roles`
- `Manage Guild`
- `Create Instant Invite`
- `Send Messages`
- `Manage Messages`
- `Read Message History`
- `Add Reactions`
- `Pin Messages` si tu veux executer le scenario optionnel `TestAccResourceDiscordMessagePinnedContent`

## Execution

```bash
TF_ACC=1 DISCORD_TOKEN=... DISCORD_TEST_SERVER_ID=... go test -v ./discord -run 'TestAcc'
```

Smoke suite minimale recommandee, reprise par la CI optionnelle :

```bash
TF_ACC=1 DISCORD_TOKEN=... DISCORD_TEST_SERVER_ID=... \
  go test -count=1 -v ./discord -run 'TestAccResourceDiscord(ForumChannel|ManagedServerCommunity|Role(Ordering)?|ServerOnboarding|SystemChannel|WelcomeScreen)$'
```

## GitHub Actions optionnelle

- Workflow manuel : `.github/workflows/acceptance-smoke.yml`
- Secrets requis :
  - `DISCORD_TOKEN`
  - `DISCORD_TEST_SERVER_ID`
- Le workflow est volontairement serialize pour eviter que deux runs modifient la meme sandbox Discord en parallele.

## Notes

- Sans `TF_ACC=1`, les tests d'acceptance Terraform sont ignores par le SDK.
- Sans `DISCORD_TEST_SERVER_ID`, les tests qui reutilisent un serveur sandbox existant sont sautes explicitement.
- Le provider ne cree pas automatiquement le vrai serveur beta Ansyo : la sandbox doit rester separee du serveur produit.
- Certains tests de role supposent aussi que la hierarchie Discord autorise le bot a reordonner les roles.
