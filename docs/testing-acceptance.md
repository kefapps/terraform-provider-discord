# Acceptance Sandbox

Le fork s'appuie sur la convention upstream `DISCORD_TOKEN` + `DISCORD_TEST_SERVER_ID` pour les tests d'acceptance Terraform.

## Variables d'environnement

- `TF_ACC=1`
- `DISCORD_TOKEN=<bot token sans prefixe Bot >`
- `DISCORD_TEST_SERVER_ID=<guild id sandbox>`

## Sandbox recommandee

- Creer un serveur Discord dedie aux tests d'acceptance.
- Inviter le bot de test avant le premier run.
- Reserver quelques salons texte jetables pour les liaisons Community (`rules_channel_id`, `public_updates_channel_id`) si le scenario de test ne les cree pas lui-meme.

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

## Execution

```bash
TF_ACC=1 DISCORD_TOKEN=... DISCORD_TEST_SERVER_ID=... go test -v ./discord -run 'TestAcc'
```

## Notes

- Sans `TF_ACC=1`, les tests d'acceptance Terraform sont ignores par le SDK.
- Sans `DISCORD_TEST_SERVER_ID`, les tests qui reutilisent un serveur sandbox existant sont sautes explicitement.
- Le provider ne cree pas automatiquement le vrai serveur beta Ansyo : la sandbox doit rester separee du serveur produit.
