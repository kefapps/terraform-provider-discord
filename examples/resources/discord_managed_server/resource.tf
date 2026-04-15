resource "discord_managed_server" "my_server" {
  server_id                    = "my-server-id"
  description                  = "Community beta sandbox"
  preferred_locale             = "en-US"
  community_enabled            = true
  rules_channel_id             = "rules-channel-id"
  public_updates_channel_id    = "updates-channel-id"
  premium_progress_bar_enabled = true
}
