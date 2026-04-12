package discord

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceDiscordForumChannel() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceChannelCreate,
		ReadContext:   resourceChannelRead,
		UpdateContext: resourceChannelUpdate,
		DeleteContext: resourceChannelDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "A resource to create a forum channel.",
		Schema: getChannelSchema("forum", map[string]*schema.Schema{
			"topic": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Topic of the channel.",
			},
			"nsfw": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Whether the channel is NSFW.",
			},
			"rate_limit_per_user": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				Description:  "Slowmode in seconds for newly created posts.",
				ValidateFunc: validation.IntBetween(0, 21600),
			},
			"available_tag": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Tags available for threads in the forum channel.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Display name of the forum tag.",
						},
						"moderated": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Whether only moderators can apply the tag.",
						},
						"emoji_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "ID of the custom emoji used for the tag.",
						},
						"emoji_name": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Unicode emoji used for the tag.",
						},
					},
				},
			},
			"default_reaction_emoji": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Default reaction emoji for new forum posts.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"emoji_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "ID of the custom emoji used as default reaction.",
						},
						"emoji_name": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Unicode emoji used as default reaction.",
						},
					},
				},
			},
			"default_sort_order": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				Description:  "Default sort order for forum posts (`0` latest activity, `1` creation date).",
				ValidateFunc: validation.IntInSlice([]int{int(discordgo.ForumSortOrderLatestActivity), int(discordgo.ForumSortOrderCreationDate)}),
			},
			"default_forum_layout": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				Description:  "Default forum layout (`0` unset, `1` list view, `2` gallery view).",
				ValidateFunc: validation.IntInSlice([]int{int(discordgo.ForumLayoutNotSet), int(discordgo.ForumLayoutListView), int(discordgo.ForumLayoutGalleryView)}),
			},
		}),
	}
}

func validateForumChannelSettings(d *schema.ResourceData) error {
	if v, ok := d.GetOk("available_tag"); ok {
		tags := v.([]interface{})
		if len(tags) == 0 {
			return fmt.Errorf("available_tag must not be empty when set")
		}

		for index, raw := range tags {
			tag := raw.(map[string]interface{})
			name := tag["name"].(string)
			if name == "" {
				return fmt.Errorf("available_tag.%d.name must not be empty", index)
			}

			emojiID := tag["emoji_id"].(string)
			emojiName := tag["emoji_name"].(string)
			if emojiID != "" && emojiName != "" {
				return fmt.Errorf("available_tag.%d must set only one of emoji_id or emoji_name", index)
			}
		}
	}

	if v, ok := d.GetOk("default_reaction_emoji"); ok {
		reactions := v.([]interface{})
		if len(reactions) > 0 {
			reaction := reactions[0].(map[string]interface{})
			emojiID := reaction["emoji_id"].(string)
			emojiName := reaction["emoji_name"].(string)
			if (emojiID == "" && emojiName == "") || (emojiID != "" && emojiName != "") {
				return fmt.Errorf("default_reaction_emoji must set exactly one of emoji_id or emoji_name")
			}
		}
	}

	return nil
}

func expandForumTags(raw []interface{}) []discordgo.ForumTag {
	tags := make([]discordgo.ForumTag, 0, len(raw))
	for _, item := range raw {
		tag := item.(map[string]interface{})
		tags = append(tags, discordgo.ForumTag{
			Name:      tag["name"].(string),
			Moderated: tag["moderated"].(bool),
			EmojiID:   tag["emoji_id"].(string),
			EmojiName: tag["emoji_name"].(string),
		})
	}

	return tags
}

func flattenForumTags(tags []discordgo.ForumTag) []map[string]interface{} {
	if len(tags) == 0 {
		return nil
	}

	flattened := make([]map[string]interface{}, 0, len(tags))
	for _, tag := range tags {
		flattened = append(flattened, map[string]interface{}{
			"name":       tag.Name,
			"moderated":  tag.Moderated,
			"emoji_id":   tag.EmojiID,
			"emoji_name": tag.EmojiName,
		})
	}

	return flattened
}

func expandForumDefaultReaction(raw []interface{}) *discordgo.ForumDefaultReaction {
	if len(raw) == 0 {
		return nil
	}

	reaction := raw[0].(map[string]interface{})
	return &discordgo.ForumDefaultReaction{
		EmojiID:   reaction["emoji_id"].(string),
		EmojiName: reaction["emoji_name"].(string),
	}
}

func flattenForumDefaultReaction(reaction discordgo.ForumDefaultReaction) []map[string]interface{} {
	if reaction.EmojiID == "" && reaction.EmojiName == "" {
		return nil
	}

	return []map[string]interface{}{
		{
			"emoji_id":   reaction.EmojiID,
			"emoji_name": reaction.EmojiName,
		},
	}
}

func buildForumChannelAdvancedEdit(d *schema.ResourceData, includeAll bool) (*discordgo.ChannelEdit, bool) {
	edit := &discordgo.ChannelEdit{}
	hasChanges := false

	if includeAll {
		if v, ok := d.GetOk("available_tag"); ok {
			tags := expandForumTags(v.([]interface{}))
			edit.AvailableTags = &tags
			hasChanges = true
		}
		if v, ok := d.GetOk("default_reaction_emoji"); ok {
			edit.DefaultReactionEmoji = expandForumDefaultReaction(v.([]interface{}))
			hasChanges = true
		}
		if v, ok := d.GetOkExists("default_sort_order"); ok {
			value := discordgo.ForumSortOrderType(v.(int))
			edit.DefaultSortOrder = &value
			hasChanges = true
		}
		if v, ok := d.GetOkExists("default_forum_layout"); ok {
			value := discordgo.ForumLayout(v.(int))
			edit.DefaultForumLayout = &value
			hasChanges = true
		}

		return edit, hasChanges
	}

	if d.HasChange("available_tag") {
		tags := expandForumTags(d.Get("available_tag").([]interface{}))
		edit.AvailableTags = &tags
		hasChanges = true
	}
	if d.HasChange("default_reaction_emoji") {
		reaction := expandForumDefaultReaction(d.Get("default_reaction_emoji").([]interface{}))
		if reaction == nil {
			reaction = &discordgo.ForumDefaultReaction{}
		}
		edit.DefaultReactionEmoji = reaction
		hasChanges = true
	}
	if d.HasChange("default_sort_order") {
		value := discordgo.ForumSortOrderType(d.Get("default_sort_order").(int))
		edit.DefaultSortOrder = &value
		hasChanges = true
	}
	if d.HasChange("default_forum_layout") {
		value := discordgo.ForumLayout(d.Get("default_forum_layout").(int))
		edit.DefaultForumLayout = &value
		hasChanges = true
	}

	return edit, hasChanges
}
