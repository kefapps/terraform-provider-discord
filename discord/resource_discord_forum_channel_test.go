package discord

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccResourceDiscordForumChannel(t *testing.T) {
	testServerID := os.Getenv("DISCORD_TEST_SERVER_ID")
	if testServerID == "" {
		t.Skip("DISCORD_TEST_SERVER_ID envvar must be set for acceptance tests")
	}
	name := "discord_forum_channel.example"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordForumChannel(testServerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "server_id", testServerID),
					resource.TestCheckResourceAttr(name, "name", "terraform-forum-channel"),
					resource.TestCheckResourceAttr(name, "type", "forum"),
					resource.TestCheckResourceAttr(name, "position", "1"),
					resource.TestCheckResourceAttrSet(name, "channel_id"),
					resource.TestCheckResourceAttr(name, "topic", "Testing forum channel"),
					resource.TestCheckResourceAttr(name, "nsfw", "false"),
					resource.TestCheckResourceAttr(name, "rate_limit_per_user", "60"),
					resource.TestCheckResourceAttr(name, "available_tag.#", "2"),
					resource.TestCheckResourceAttr(name, "available_tag.0.name", "bloquant"),
					resource.TestCheckResourceAttr(name, "available_tag.1.name", "ux"),
					resource.TestCheckResourceAttr(name, "default_reaction_emoji.#", "1"),
					resource.TestCheckResourceAttr(name, "default_reaction_emoji.0.emoji_name", "🔥"),
					resource.TestCheckResourceAttr(name, "default_sort_order", "0"),
					resource.TestCheckResourceAttr(name, "default_forum_layout", "1"),
					resource.TestCheckResourceAttr(name, "sync_perms_with_category", "false"),
				),
			},
		},
	})
}

func TestBuildForumChannelAdvancedEdit(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordForumChannel().Schema, map[string]interface{}{
		"server_id": "server-123",
		"name":      "bugs-beta",
		"available_tag": []interface{}{
			map[string]interface{}{
				"name":       "bloquant",
				"moderated":  true,
				"emoji_name": "🔥",
			},
			map[string]interface{}{
				"name":      "ux",
				"moderated": false,
				"emoji_id":  "emoji-123",
			},
		},
		"default_reaction_emoji": []interface{}{
			map[string]interface{}{
				"emoji_name": "💡",
			},
		},
		"default_sort_order":   int(discordgo.ForumSortOrderCreationDate),
		"default_forum_layout": int(discordgo.ForumLayoutGalleryView),
	})

	edit, hasChanges := buildForumChannelAdvancedEdit(data, true)
	if !hasChanges {
		t.Fatal("expected advanced forum edit to contain changes")
	}
	if edit.AvailableTags == nil || len(*edit.AvailableTags) != 2 {
		t.Fatalf("expected two tags, got %#v", edit.AvailableTags)
	}
	if edit.DefaultReactionEmoji == nil || edit.DefaultReactionEmoji.EmojiName != "💡" {
		t.Fatalf("expected default reaction emoji to be mapped, got %#v", edit.DefaultReactionEmoji)
	}
	if edit.DefaultSortOrder == nil || *edit.DefaultSortOrder != discordgo.ForumSortOrderCreationDate {
		t.Fatalf("expected default sort order to be creation date, got %#v", edit.DefaultSortOrder)
	}
	if edit.DefaultForumLayout == nil || *edit.DefaultForumLayout != discordgo.ForumLayoutGalleryView {
		t.Fatalf("expected default forum layout to be gallery, got %#v", edit.DefaultForumLayout)
	}

	expectedTags := []discordgo.ForumTag{
		{Name: "bloquant", Moderated: true, EmojiName: "🔥"},
		{Name: "ux", EmojiID: "emoji-123"},
	}
	if !reflect.DeepEqual(*edit.AvailableTags, expectedTags) {
		t.Fatalf("expected tags %v, got %v", expectedTags, *edit.AvailableTags)
	}
}

func TestValidateForumChannelSettingsRejectsInvalidReaction(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordForumChannel().Schema, map[string]interface{}{
		"server_id": "server-123",
		"name":      "bugs-beta",
		"default_reaction_emoji": []interface{}{
			map[string]interface{}{
				"emoji_id":   "emoji-123",
				"emoji_name": "🔥",
			},
		},
	})

	if err := validateForumChannelSettings(data); err == nil {
		t.Fatal("expected invalid default reaction emoji to fail validation")
	}
}

func testAccResourceDiscordForumChannel(serverID string) string {
	return fmt.Sprintf(`
	resource "discord_forum_channel" "example" {
	  server_id = "%[1]s"
      name = "terraform-forum-channel"
      position = 1
      topic = "Testing forum channel"
      nsfw = false
      rate_limit_per_user = 60
      default_sort_order = 0
      default_forum_layout = 1
      available_tag {
        name = "bloquant"
        moderated = true
        emoji_name = "🔥"
      }
      available_tag {
        name = "ux"
      }
      default_reaction_emoji {
        emoji_name = "🔥"
      }
      sync_perms_with_category = false
	}`, serverID)
}
