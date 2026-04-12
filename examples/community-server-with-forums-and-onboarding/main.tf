resource "discord_category_channel" "infos" {
  server_id = var.server_id
  name      = "infos"
  position  = 0
}

resource "discord_category_channel" "feedback" {
  server_id = var.server_id
  name      = "feedback"
  position  = 1
}

resource "discord_category_channel" "support" {
  server_id = var.server_id
  name      = "support"
  position  = 2
}

resource "discord_text_channel" "rules" {
  server_id                = var.server_id
  name                     = "rules-and-welcome"
  category                 = discord_category_channel.infos.id
  sync_perms_with_category = false
  position                 = 0
  topic                    = "Rules, onboarding context, and important links."
}

resource "discord_text_channel" "updates" {
  server_id                = var.server_id
  name                     = "product-updates"
  category                 = discord_category_channel.infos.id
  sync_perms_with_category = false
  position                 = 1
  topic                    = "Official updates for members of the community."
}

resource "discord_text_channel" "incidents" {
  server_id                = var.server_id
  name                     = "incident-status"
  category                 = discord_category_channel.infos.id
  sync_perms_with_category = false
  position                 = 2
  topic                    = "Incidents, degradation reports, and recovery updates."
}

resource "discord_text_channel" "release_notes" {
  server_id                = var.server_id
  name                     = "release-notes"
  category                 = discord_category_channel.infos.id
  sync_perms_with_category = false
  position                 = 3
  topic                    = "Detailed release notes for the community."
}

resource "discord_forum_channel" "bugs" {
  server_id                = var.server_id
  name                     = "bugs"
  category                 = discord_category_channel.feedback.id
  sync_perms_with_category = true
  position                 = 0
  topic                    = "One thread per bug report, with steps, impact, and screenshots."
  rate_limit_per_user      = 60
  default_sort_order       = 0
  default_forum_layout     = 1

  available_tag {
    name       = "blocking"
    moderated  = true
    emoji_name = "🔥"
  }

  available_tag {
    name       = "ux"
    emoji_name = "🧭"
  }

  default_reaction_emoji {
    emoji_name = "🐞"
  }
}

resource "discord_forum_channel" "ideas" {
  server_id                = var.server_id
  name                     = "ideas"
  category                 = discord_category_channel.feedback.id
  sync_perms_with_category = true
  position                 = 1
  topic                    = "Share product ideas, workflow improvements, and feedback."
  rate_limit_per_user      = 60
  default_sort_order       = 0
  default_forum_layout     = 1

  available_tag {
    name       = "workflow"
    emoji_name = "🛠"
  }

  available_tag {
    name       = "insight"
    emoji_name = "💡"
  }

  default_reaction_emoji {
    emoji_name = "💡"
  }
}

resource "discord_text_channel" "help" {
  server_id                = var.server_id
  name                     = "help-and-questions"
  category                 = discord_category_channel.support.id
  sync_perms_with_category = true
  position                 = 0
  topic                    = "Questions, clarification requests, and support."
}

resource "discord_managed_server" "community" {
  server_id                     = var.server_id
  description                   = "Community server with forums, onboarding, and invite links."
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
  description = "Pick where to start: read the rules, report bugs, or ask for help."

  welcome_channel {
    channel_id  = discord_text_channel.rules.id
    description = "Read the rules and understand the server."
    emoji_name  = "📘"
  }

  welcome_channel {
    channel_id  = discord_forum_channel.bugs.id
    description = "Open a thread for a bug or blocker."
    emoji_name  = "🐛"
  }

  welcome_channel {
    channel_id  = discord_text_channel.help.id
    description = "Ask questions and get support."
    emoji_name  = "❓"
  }

  depends_on = [discord_managed_server.community]
}

resource "discord_server_onboarding" "community" {
  server_id = var.server_id
  enabled   = true
  mode      = 1

  default_channel_ids = [
    discord_text_channel.rules.id,
    discord_text_channel.updates.id,
    discord_text_channel.incidents.id,
    discord_text_channel.release_notes.id,
    discord_forum_channel.bugs.id,
    discord_forum_channel.ideas.id,
    discord_text_channel.help.id,
  ]

  prompt {
    title         = "What do you want to do first?"
    type          = 0
    single_select = false
    required      = true
    in_onboarding = true

    option {
      title       = "Report a bug"
      description = "Open a structured thread in the bugs forum."
      emoji_name  = "🐞"
      channel_ids = [discord_forum_channel.bugs.id]
    }

    option {
      title       = "Share an idea"
      description = "Suggest a workflow or product improvement."
      emoji_name  = "💡"
      channel_ids = [discord_forum_channel.ideas.id]
    }

    option {
      title       = "Ask a question"
      description = "Get help from moderators and other members."
      emoji_name  = "❓"
      channel_ids = [discord_text_channel.help.id]
    }
  }

  prompt {
    title         = "What do you want to follow?"
    type          = 0
    single_select = false
    required      = false
    in_onboarding = true

    option {
      title       = "Release notes"
      description = "Read detailed release notes."
      emoji_name  = "📝"
      channel_ids = [discord_text_channel.release_notes.id]
    }

    option {
      title       = "Incidents"
      description = "Track incidents and recovery updates."
      emoji_name  = "🚨"
      channel_ids = [discord_text_channel.incidents.id]
    }
  }

  depends_on = [discord_managed_server.community]
}

resource "discord_invite" "community" {
  channel_id = discord_text_channel.rules.id
  max_age    = 86400
  max_uses   = 0
  temporary  = false

  depends_on = [discord_managed_server.community]
}
