resource "discord_text_channel" "rules" {
  server_id                = var.server_id
  name                     = "rules-and-welcome"
  sync_perms_with_category = false
  topic                    = "Server rules, beta context, and first steps."
}

resource "discord_text_channel" "updates" {
  server_id                = var.server_id
  name                     = "product-updates"
  sync_perms_with_category = false
  topic                    = "Official product updates for the community."
}

resource "discord_text_channel" "general" {
  server_id                = var.server_id
  name                     = "general-chat"
  sync_perms_with_category = false
  topic                    = "General discussion for the community."
}

resource "discord_managed_server" "community" {
  server_id                     = var.server_id
  description                   = "Minimal Community server managed by Terraform."
  preferred_locale              = "en-US"
  community_enabled             = true
  rules_channel_id              = discord_text_channel.rules.id
  public_updates_channel_id     = discord_text_channel.updates.id
  default_message_notifications = 1
  explicit_content_filter       = 2
  verification_level            = 1
}

resource "discord_welcome_screen" "community" {
  server_id   = var.server_id
  enabled     = true
  description = "Welcome to the community. Start with the rules, then introduce yourself."

  welcome_channel {
    channel_id  = discord_text_channel.rules.id
    description = "Read the server rules and onboarding notes."
    emoji_name  = "📘"
  }

  welcome_channel {
    channel_id  = discord_text_channel.general.id
    description = "Say hello and start the conversation."
    emoji_name  = "👋"
  }

  depends_on = [discord_managed_server.community]
}
