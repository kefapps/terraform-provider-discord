resource "discord_forum_channel" "bugs_beta" {
  server_id            = "my-server-id"
  name                 = "bugs-beta"
  position             = 1
  topic                = "Collecte structuree des retours beta"
  rate_limit_per_user  = 60
  default_sort_order   = 0
  default_forum_layout = 1

  available_tag {
    name       = "bloquant"
    moderated  = true
    emoji_name = "🔥"
  }

  available_tag {
    name = "ux"
  }

  default_reaction_emoji {
    emoji_name = "📝"
  }
}
