output "invite_url" {
  value = "https://discord.gg/${discord_invite.community.code}"
}

output "rules_channel_id" {
  value = discord_text_channel.rules.id
}

output "bugs_forum_id" {
  value = discord_forum_channel.bugs.id
}

output "ideas_forum_id" {
  value = discord_forum_channel.ideas.id
}
