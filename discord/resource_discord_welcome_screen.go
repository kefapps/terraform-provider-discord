package discord

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceDiscordWelcomeScreen() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceWelcomeScreenCreate,
		ReadContext:   resourceWelcomeScreenRead,
		UpdateContext: resourceWelcomeScreenUpdate,
		DeleteContext: resourceWelcomeScreenDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Description: "Manages the server welcome screen shown on Community servers. The underlying Discord API is only available on Community servers, and the welcome screen is enabled when the guild exposes the `WELCOME_SCREEN_ENABLED` feature.",

		Schema: map[string]*schema.Schema{
			"server_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The ID of the server to configure.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the welcome screen is enabled.",
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Description shown at the top of the welcome screen.",
			},
			"welcome_channel": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    5,
				Description: "Channels highlighted in the welcome screen. Discord supports up to 5 welcome channels.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"channel_id": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Channel ID exposed in the welcome screen.",
						},
						"description": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Description shown under the channel name.",
						},
						"emoji_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Custom emoji ID for the welcome channel entry.",
						},
						"emoji_name": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Unicode emoji or custom emoji name for the welcome channel entry.",
						},
					},
				},
			},
		},
	}
}

func resourceWelcomeScreenCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	serverID := d.Get("server_id").(string)
	d.SetId(serverID)

	return resourceWelcomeScreenUpsert(ctx, d, m, serverID)
}

func resourceWelcomeScreenRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Context).Session
	serverID := d.Id()

	guild, err := client.Guild(serverID, discordgo.WithContext(ctx))
	if err != nil {
		d.SetId("")
		return nil
	}

	enabled := hasGuildFeature(guild.Features, discordgo.GuildFeatureWelcomeScreenEnabled)
	screen, err := guildWelcomeScreenGet(client, serverID, discordgo.WithContext(ctx))
	if err != nil {
		if isUnknownGuildWelcomeScreenError(err) {
			return setWelcomeScreenResourceData(d, nil, enabled)
		}

		return diag.Errorf("Failed to fetch welcome screen for server %s: %s", serverID, err.Error())
	}

	return setWelcomeScreenResourceData(d, screen, enabled)
}

func resourceWelcomeScreenUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	return resourceWelcomeScreenUpsert(ctx, d, m, d.Id())
}

func resourceWelcomeScreenDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Context).Session
	serverID := d.Id()
	disabled := false

	payload := &guildWelcomeScreenEdit{
		Enabled:         &disabled,
		Description:     nil,
		WelcomeChannels: []guildWelcomeScreenChannel{},
	}

	_, err := guildWelcomeScreenEditRequest(client, serverID, payload, discordgo.WithContext(ctx))
	if err != nil && !isUnknownGuildWelcomeScreenError(err) {
		return diag.Errorf("Failed to disable welcome screen for server %s: %s", serverID, err.Error())
	}

	d.SetId("")
	return nil
}

func resourceWelcomeScreenUpsert(ctx context.Context, d *schema.ResourceData, m interface{}, serverID string) diag.Diagnostics {
	client := m.(*Context).Session

	guild, err := client.Guild(serverID, discordgo.WithContext(ctx))
	if err != nil {
		return diag.Errorf("Server does not exist with ID %s: %s", serverID, err.Error())
	}

	if d.Get("enabled").(bool) && !hasGuildFeature(guild.Features, discordgo.GuildFeatureCommunity) {
		return diag.Errorf("Welcome screen can only be enabled on Community servers; server %s is missing the COMMUNITY feature", serverID)
	}

	if diags := validateWelcomeScreenChannels(ctx, client, serverID, d.Get("welcome_channel").([]interface{})); diags != nil {
		return diags
	}

	payload := buildWelcomeScreenFromResourceData(d)
	if _, err := guildWelcomeScreenEditRequest(client, serverID, payload, discordgo.WithContext(ctx)); err != nil {
		return diag.Errorf("Failed to update welcome screen for server %s: %s", serverID, err.Error())
	}

	return resourceWelcomeScreenRead(ctx, d, m)
}

func validateWelcomeScreenChannels(ctx context.Context, client *discordgo.Session, serverID string, rawChannels []interface{}) diag.Diagnostics {
	seen := make(map[string]struct{}, len(rawChannels))

	for i, raw := range rawChannels {
		welcomeChannel := raw.(map[string]interface{})
		channelID := welcomeChannel["channel_id"].(string)
		if _, exists := seen[channelID]; exists {
			return diag.Errorf("welcome_channel.%d.channel_id duplicates %q", i, channelID)
		}
		seen[channelID] = struct{}{}

		if err := validateTextCompatibleChannel(ctx, client, serverID, fmt.Sprintf("welcome_channel.%d.channel_id", i), channelID); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func buildWelcomeScreenFromResourceData(d *schema.ResourceData) *guildWelcomeScreenEdit {
	enabled := d.Get("enabled").(bool)
	description := d.Get("description").(string)

	return &guildWelcomeScreenEdit{
		Enabled:         &enabled,
		Description:     &description,
		WelcomeChannels: expandWelcomeScreenChannels(d.Get("welcome_channel").([]interface{})),
	}
}

func expandWelcomeScreenChannels(rawChannels []interface{}) []guildWelcomeScreenChannel {
	channels := make([]guildWelcomeScreenChannel, 0, len(rawChannels))

	for _, raw := range rawChannels {
		channelMap := raw.(map[string]interface{})
		channel := guildWelcomeScreenChannel{
			ChannelID:   channelMap["channel_id"].(string),
			Description: stringPtr(channelMap["description"].(string)),
		}

		if emojiID := channelMap["emoji_id"].(string); emojiID != "" {
			channel.EmojiID = stringPtr(emojiID)
		}
		if emojiName := channelMap["emoji_name"].(string); emojiName != "" {
			channel.EmojiName = stringPtr(emojiName)
		}

		channels = append(channels, channel)
	}

	return channels
}

func setWelcomeScreenResourceData(d *schema.ResourceData, screen *guildWelcomeScreen, enabled bool) diag.Diagnostics {
	d.Set("server_id", d.Id())
	d.Set("enabled", enabled)

	description := ""
	welcomeChannels := make([]interface{}, 0)
	if screen != nil {
		description = stringValue(screen.Description)
		welcomeChannels = flattenWelcomeScreenChannels(screen.WelcomeChannels)
	}

	if err := d.Set("description", description); err != nil {
		return diag.Errorf("Failed to set description: %s", err.Error())
	}
	if err := d.Set("welcome_channel", welcomeChannels); err != nil {
		return diag.Errorf("Failed to set welcome_channel: %s", err.Error())
	}

	return nil
}

func flattenWelcomeScreenChannels(channels []guildWelcomeScreenChannel) []interface{} {
	result := make([]interface{}, 0, len(channels))
	for _, channel := range channels {
		result = append(result, map[string]interface{}{
			"channel_id":  channel.ChannelID,
			"description": stringValue(channel.Description),
			"emoji_id":    stringValue(channel.EmojiID),
			"emoji_name":  stringValue(channel.EmojiName),
		})
	}

	return result
}

type guildWelcomeScreen struct {
	Description     *string                     `json:"description"`
	WelcomeChannels []guildWelcomeScreenChannel `json:"welcome_channels"`
}

type guildWelcomeScreenEdit struct {
	Enabled         *bool                       `json:"enabled"`
	Description     *string                     `json:"description"`
	WelcomeChannels []guildWelcomeScreenChannel `json:"welcome_channels"`
}

type guildWelcomeScreenChannel struct {
	ChannelID   string  `json:"channel_id"`
	Description *string `json:"description"`
	EmojiID     *string `json:"emoji_id"`
	EmojiName   *string `json:"emoji_name"`
}

func guildWelcomeScreenGet(session *discordgo.Session, guildID string, options ...discordgo.RequestOption) (*guildWelcomeScreen, error) {
	endpoint := endpointGuildWelcomeScreen(guildID)
	body, err := session.RequestWithBucketID("GET", endpoint, nil, endpoint, options...)
	if err != nil {
		return nil, err
	}

	var screen guildWelcomeScreen
	if err := json.Unmarshal(body, &screen); err != nil {
		return nil, fmt.Errorf("failed to decode welcome screen response: %w", err)
	}

	return &screen, nil
}

func guildWelcomeScreenEditRequest(session *discordgo.Session, guildID string, payload *guildWelcomeScreenEdit, options ...discordgo.RequestOption) (*guildWelcomeScreen, error) {
	endpoint := endpointGuildWelcomeScreen(guildID)
	body, err := session.RequestWithBucketID("PATCH", endpoint, payload, endpoint, options...)
	if err != nil {
		return nil, err
	}

	var screen guildWelcomeScreen
	if err := json.Unmarshal(body, &screen); err != nil {
		return nil, fmt.Errorf("failed to decode welcome screen update response: %w", err)
	}

	return &screen, nil
}

func endpointGuildWelcomeScreen(guildID string) string {
	return discordgo.EndpointGuild(guildID) + "/welcome-screen"
}

func isUnknownGuildWelcomeScreenError(err error) bool {
	restErr, ok := err.(*discordgo.RESTError)
	if !ok || restErr.Message == nil {
		return false
	}

	return restErr.Message.Code == discordgo.ErrCodeUnknownGuildWelcomeScreen
}

func stringPtr(v string) *string {
	return &v
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}
