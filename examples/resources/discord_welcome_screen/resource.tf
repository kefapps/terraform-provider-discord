resource "discord_welcome_screen" "example" {
  server_id   = "my-server-id"
  enabled     = true
  description = "Bienvenue sur le serveur beta"

  welcome_channel {
    channel_id  = "rules-channel-id"
    description = "Lire les regles et le contexte beta"
    emoji_name  = "📘"
  }

  welcome_channel {
    channel_id  = "bugs-forum-id"
    description = "Signaler un bug ou un blocage"
    emoji_name  = "🐛"
  }
}
