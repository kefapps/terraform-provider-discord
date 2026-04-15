package discord

import (
	"errors"
	"fmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/bwmarrin/discordgo"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/polds/imgbase64"
	"golang.org/x/net/context"
)

func baseServerSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"region": {
			Type:        schema.TypeString,
			Optional:    true,
			Computed:    true,
			Description: "Region of the server.",
		},
		"verification_level": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     0,
			Description: "Verification level of the server.",
			ValidateFunc: func(val interface{}, key string) (warns []string, errors []error) {
				v := val.(int)
				if v > 4 || v < 0 {
					errors = append(errors, fmt.Errorf("verification_level must be between 0 and 4 inclusive, got: %d", v))
				}

				return
			},
		},
		"explicit_content_filter": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     0,
			Description: "Explicit content filter level of the server.",
			ValidateFunc: func(val interface{}, key string) (warns []string, errors []error) {
				v := val.(int)
				if v > 2 || v < 0 {
					errors = append(errors, fmt.Errorf("explicit_content_filter must be between 0 and 2 inclusive, got: %d", v))
				}

				return
			},
		},
		"default_message_notifications": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     0,
			Description: "Default message notification settings. (`0` = all messages, `1` = mentions)",
			ValidateFunc: func(val interface{}, key string) (warns []string, errors []error) {
				v := val.(int)
				if v != 0 && v != 1 {
					errors = append(errors, fmt.Errorf("default_message_notifications must be 0 or 1, got: %d", v))
				}

				return
			},
		},
		"afk_channel_id": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "ID of the channel AFK users will be moved to.",
		},
		"afk_timeout": {
			Type:         schema.TypeInt,
			Optional:     true,
			Default:      300,
			Description:  "How many seconds before moving an AFK user.",
			ValidateFunc: validation.IntInSlice([]int{60, 300, 900, 1800, 3600}),
		},
		"description": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Description of the server.",
		},
		"preferred_locale": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Preferred locale of the server.",
		},
		"rules_channel_id": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "ID of the rules channel for Community servers. Must reference a text or news channel visible to the bot.",
		},
		"public_updates_channel_id": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "ID of the public updates channel for Community servers. Must reference a text or news channel visible to the bot.",
		},
		"premium_progress_bar_enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Whether the server boost progress bar is enabled.",
		},
		"community_enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Adds the COMMUNITY feature without removing any existing features.",
			DiffSuppressFunc: func(_ string, _ string, new string, _ *schema.ResourceData) bool {
				return new == "false"
			},
		},
		"icon_url": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Remote URL to set the icon of the server to.",
		},
		"icon_data_uri": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Data URI of an image to set the server icon to. Overrides `icon_url`.",
		},
		"icon_hash": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Hash of the icon.",
		},
		"splash_url": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Remote URL to set the splash image of the server to.",
		},
		"splash_data_uri": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Data URI of an image to set the splash image of the server to. Overrides `splash_url`",
		},
		"splash_hash": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Hash of the splash.",
		},
		"owner_id": {
			Type:        schema.TypeString,
			Optional:    true,
			Computed:    true,
			Description: "Owner ID of the server. Setting this will transfer ownership.",
		},
		"id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The ID of the server.",
		},
		"roles": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "List of roles in the server.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"name": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The name of the role.",
					},
					"permissions": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "The permission bits of the role.",
					},
					"color": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "Integer representation of the role color with decimal color code.",
					},
					"hoist": {
						Type:        schema.TypeBool,
						Computed:    true,
						Description: "If the role is hoisted.",
					},
					"mentionable": {
						Type:        schema.TypeBool,
						Computed:    true,
						Description: "If the role is mentionable.",
					},
					"position": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "Position of the role. This is reverse indexed, with `@everyone` being `0`.",
					},
					"managed": {
						Type:        schema.TypeBool,
						Computed:    true,
						Description: "If role is managed by another service.",
					},
					"id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The ID of the role.",
					},
				},
			},
		},
	}
}

func managedServerSchema() map[string]*schema.Schema {
	res := baseServerSchema()

	res["server_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The ID of the server to manage.",
	}
	res["name"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Computed:    true,
		Description: "Name of the server.",
	}

	return res
}

func hasGuildFeature(features []discordgo.GuildFeature, target discordgo.GuildFeature) bool {
	for _, feature := range features {
		if feature == target {
			return true
		}
	}

	return false
}

func mergeGuildFeatures(features []discordgo.GuildFeature, target discordgo.GuildFeature) []discordgo.GuildFeature {
	if hasGuildFeature(features, target) {
		return features
	}

	merged := make([]discordgo.GuildFeature, 0, len(features)+1)
	merged = append(merged, features...)
	merged = append(merged, target)

	return merged
}

func communityFieldsConfigured(d *schema.ResourceData, includeAll bool) bool {
	keys := []string{
		"description",
		"preferred_locale",
		"rules_channel_id",
		"public_updates_channel_id",
		"premium_progress_bar_enabled",
	}

	for _, key := range keys {
		if includeAll {
			if key == "premium_progress_bar_enabled" {
				if _, ok := d.GetOkExists(key); ok {
					return true
				}
				continue
			}

			if _, ok := d.GetOk(key); ok {
				return true
			}
			continue
		}

		if d.HasChange(key) {
			return true
		}
	}

	return false
}

func buildServerMutableGuildParams(d *schema.ResourceData, server *discordgo.Guild, includeAll bool) (*discordgo.GuildParams, bool, error) {
	params := &discordgo.GuildParams{}
	edit := false

	if includeAll {
		if v, ok := d.GetOk("icon_url"); ok {
			params.Icon = imgbase64.FromRemote(v.(string))
			edit = true
		}
		if v, ok := d.GetOk("icon_data_uri"); ok {
			params.Icon = v.(string)
			edit = true
		}
		if v, ok := d.GetOk("splash_url"); ok {
			params.Splash = imgbase64.FromRemote(v.(string))
			edit = true
		}
		if v, ok := d.GetOk("splash_data_uri"); ok {
			params.Splash = v.(string)
			edit = true
		}
		if v, ok := d.GetOk("afk_channel_id"); ok {
			params.AfkChannelID = v.(string)
			edit = true
		}

		params.Region = d.Get("region").(string)
		params.AfkTimeout = d.Get("afk_timeout").(int)
		params.DefaultMessageNotifications = d.Get("default_message_notifications").(int)
		params.ExplicitContentFilter = d.Get("explicit_content_filter").(int)
		verificationLevel := discordgo.VerificationLevel(d.Get("verification_level").(int))
		params.VerificationLevel = &verificationLevel
		edit = true
	} else {
		if d.HasChange("icon_url") {
			params.Icon = imgbase64.FromRemote(d.Get("icon_url").(string))
			edit = true
		}
		if d.HasChange("icon_data_uri") {
			params.Icon = d.Get("icon_data_uri").(string)
			edit = true
		}
		if d.HasChange("splash_url") {
			params.Splash = imgbase64.FromRemote(d.Get("splash_url").(string))
			edit = true
		}
		if d.HasChange("splash_data_uri") {
			params.Splash = d.Get("splash_data_uri").(string)
			edit = true
		}
		if d.HasChange("afk_channel_id") {
			params.AfkChannelID = d.Get("afk_channel_id").(string)
			edit = true
		}
		if d.HasChange("afk_timeout") {
			params.AfkTimeout = d.Get("afk_timeout").(int)
			edit = true
		}
		if d.HasChange("verification_level") {
			verificationLevel := discordgo.VerificationLevel(d.Get("verification_level").(int))
			params.VerificationLevel = &verificationLevel
			edit = true
		}
		if d.HasChange("default_message_notifications") {
			params.DefaultMessageNotifications = d.Get("default_message_notifications").(int)
			edit = true
		}
		if d.HasChange("explicit_content_filter") {
			params.ExplicitContentFilter = d.Get("explicit_content_filter").(int)
			edit = true
		}
		if d.HasChange("name") {
			params.Name = d.Get("name").(string)
			edit = true
		}
		if d.HasChange("region") {
			params.Region = d.Get("region").(string)
			edit = true
		}
	}

	hasCommunity := hasGuildFeature(server.Features, discordgo.GuildFeatureCommunity)
	enableCommunity := false
	if includeAll {
		if v, ok := d.GetOkExists("community_enabled"); ok {
			enableCommunity = v.(bool)
		}
	} else if d.HasChange("community_enabled") {
		enableCommunity = d.Get("community_enabled").(bool)
	}

	if communityFieldsConfigured(d, includeAll) && !hasCommunity && !enableCommunity {
		return nil, false, fmt.Errorf("community fields require an existing COMMUNITY server or community_enabled = true")
	}

	if enableCommunity {
		rulesChannelID, ok := d.GetOk("rules_channel_id")
		if !ok || rulesChannelID.(string) == "" {
			return nil, false, fmt.Errorf("rules_channel_id must be set when community_enabled = true")
		}
		publicUpdatesChannelID, ok := d.GetOk("public_updates_channel_id")
		if !ok || publicUpdatesChannelID.(string) == "" {
			return nil, false, fmt.Errorf("public_updates_channel_id must be set when community_enabled = true")
		}

		if !hasCommunity {
			params.Features = mergeGuildFeatures(server.Features, discordgo.GuildFeatureCommunity)
			edit = true
		}
	}

	if includeAll {
		if v, ok := d.GetOk("description"); ok {
			params.Description = v.(string)
			edit = true
		}
		if v, ok := d.GetOk("preferred_locale"); ok {
			params.PreferredLocale = discordgo.Locale(v.(string))
			edit = true
		}
		if v, ok := d.GetOk("rules_channel_id"); ok {
			params.RulesChannelID = v.(string)
			edit = true
		}
		if v, ok := d.GetOk("public_updates_channel_id"); ok {
			params.PublicUpdatesChannelID = v.(string)
			edit = true
		}
		if v, ok := d.GetOkExists("premium_progress_bar_enabled"); ok {
			value := v.(bool)
			params.PremiumProgressBarEnabled = &value
			edit = true
		}
	} else {
		if d.HasChange("description") {
			params.Description = d.Get("description").(string)
			edit = true
		}
		if d.HasChange("preferred_locale") {
			params.PreferredLocale = discordgo.Locale(d.Get("preferred_locale").(string))
			edit = true
		}
		if d.HasChange("rules_channel_id") {
			params.RulesChannelID = d.Get("rules_channel_id").(string)
			edit = true
		}
		if d.HasChange("public_updates_channel_id") {
			params.PublicUpdatesChannelID = d.Get("public_updates_channel_id").(string)
			edit = true
		}
		if d.HasChange("premium_progress_bar_enabled") {
			value := d.Get("premium_progress_bar_enabled").(bool)
			params.PremiumProgressBarEnabled = &value
			edit = true
		}
	}

	return params, edit, nil
}

func shouldUseCommunityBootstrapTwoPhase(d *schema.ResourceData, server *discordgo.Guild, includeAll bool) bool {
	if hasGuildFeature(server.Features, discordgo.GuildFeatureCommunity) {
		return false
	}

	if includeAll {
		if v, ok := d.GetOkExists("community_enabled"); ok {
			return v.(bool)
		}
		return false
	}

	return d.HasChange("community_enabled") && d.Get("community_enabled").(bool)
}

func buildCommunityBootstrapGuildParams(d *schema.ResourceData, server *discordgo.Guild) *discordgo.GuildParams {
	return &discordgo.GuildParams{
		Features:               mergeGuildFeatures(server.Features, discordgo.GuildFeatureCommunity),
		RulesChannelID:         d.Get("rules_channel_id").(string),
		PublicUpdatesChannelID: d.Get("public_updates_channel_id").(string),
	}
}

func postCommunityBootstrapEditRequired(d *schema.ResourceData, includeAll bool) bool {
	if includeAll {
		return true
	}

	keys := []string{
		"icon_url",
		"icon_data_uri",
		"splash_url",
		"splash_data_uri",
		"afk_channel_id",
		"afk_timeout",
		"verification_level",
		"default_message_notifications",
		"explicit_content_filter",
		"name",
		"region",
		"description",
		"preferred_locale",
		"premium_progress_bar_enabled",
		"owner_id",
	}
	for _, key := range keys {
		if d.HasChange(key) {
			return true
		}
	}

	return false
}

func buildPostCommunityBootstrapGuildParams(params *discordgo.GuildParams, d *schema.ResourceData, includeAll bool) (*discordgo.GuildParams, bool) {
	postBootstrapParams := *params
	postBootstrapParams.Features = nil
	postBootstrapParams.RulesChannelID = ""
	postBootstrapParams.PublicUpdatesChannelID = ""

	return &postBootstrapParams, postCommunityBootstrapEditRequired(d, includeAll)
}

func buildPostCommunityBootstrapPayload(params *discordgo.GuildParams, d *schema.ResourceData, includeAll bool) (map[string]interface{}, error) {
	data, err := discordgo.Marshal(params)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{}
	if err := discordgo.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("%w: %s", discordgo.ErrJSONUnmarshal, err)
	}

	// discordgo.GuildParams omits zero-valued ints, but these are valid values
	// for guild notification and content-filter settings.
	if includeAll || d.HasChange("default_message_notifications") {
		payload["default_message_notifications"] = d.Get("default_message_notifications").(int)
	}
	if includeAll || d.HasChange("explicit_content_filter") {
		payload["explicit_content_filter"] = d.Get("explicit_content_filter").(int)
	}

	return payload, nil
}

func editGuildPostCommunityBootstrap(ctx context.Context, client *discordgo.Session, guildID string, params *discordgo.GuildParams, d *schema.ResourceData, includeAll bool) (*discordgo.Guild, error) {
	payload, err := buildPostCommunityBootstrapPayload(params, d, includeAll)
	if err != nil {
		return nil, err
	}

	body, err := client.RequestWithBucketID("PATCH", discordgo.EndpointGuild(guildID), payload, discordgo.EndpointGuild(guildID), discordgo.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	updatedServer := &discordgo.Guild{}
	if err := discordgo.Unmarshal(body, updatedServer); err != nil {
		return nil, fmt.Errorf("%w: %s", discordgo.ErrJSONUnmarshal, err)
	}

	return updatedServer, nil
}

func editGuild(ctx context.Context, client *discordgo.Session, server *discordgo.Guild, params *discordgo.GuildParams, edit bool, d *schema.ResourceData, includeAll bool) (*discordgo.Guild, error) {
	if !edit {
		return server, nil
	}

	if !shouldUseCommunityBootstrapTwoPhase(d, server, includeAll) {
		return client.GuildEdit(server.ID, params, discordgo.WithContext(ctx))
	}

	// Discord may ignore some mutable fields, notably description, when the same
	// PATCH also converts the guild into a Community server. Keep Terraform as a
	// single apply while splitting Discord API calls into a Community bootstrap
	// PATCH followed by the remaining mutable fields.
	updatedServer, err := client.GuildEdit(server.ID, buildCommunityBootstrapGuildParams(d, server), discordgo.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	postBootstrapParams, postBootstrapEdit := buildPostCommunityBootstrapGuildParams(params, d, includeAll)
	if !postBootstrapEdit {
		return updatedServer, nil
	}

	return editGuildPostCommunityBootstrap(ctx, client, server.ID, postBootstrapParams, d, includeAll)
}

func serverSchema() map[string]*schema.Schema {
	res := baseServerSchema()

	res["server_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "The ID of the server to manage.",
	}
	res["name"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "Name of the server.",
	}

	return res
}

func resourceDiscordServer() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceServerCreate,
		ReadContext:   resourceServerRead,
		UpdateContext: resourceServerUpdate,
		DeleteContext: resourceServerDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Description: "A resource to create a server.",
		Schema:      serverSchema(),
	}
}

func resourceDiscordManagedServer() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceServerManagedCreate,
		ReadContext:   resourceServerRead,
		UpdateContext: resourceServerUpdate,
		DeleteContext: resourceServerManagedDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Description: "A resource to create a server.",
		Schema:      managedServerSchema(),
	}
}

func resourceServerCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*Context).Session
	name := d.Get("name").(string)
	guildParams, edit, err := buildServerMutableGuildParams(d, &discordgo.Guild{}, true)
	if err != nil {
		return diag.FromErr(err)
	}

	// DiscordGo doesn't support creating a server with anything apart from a name.
	server, err := client.GuildCreate(name, discordgo.WithContext(ctx))
	if err != nil {
		return diag.Errorf("Failed to create server: %s", err.Error())
	}

	if edit {
		server, err = editGuild(ctx, client, server, guildParams, edit, d, true)
		if err != nil {
			return diag.Errorf("Failed to edit server: %s", err.Error())
		}
	}

	for _, channel := range server.Channels {
		if _, err := client.ChannelDelete(channel.ID); err != nil {
			return diag.Errorf("Failed to delete channel for new server: %s", err.Error())
		}
	}

	// Update owner's ID if the specified one is not as same as default,
	// because we will receive "User is already owner" error if update to the same one.
	ownerId := server.OwnerID
	if v, ok := d.GetOk("owner_id"); ok {
		newOwnerId := v.(string)
		if ownerId != newOwnerId {
			ownerId = newOwnerId
		}
		server, err = client.GuildEdit(server.ID, &discordgo.GuildParams{
			OwnerID: ownerId,
		}, discordgo.WithContext(ctx))
	}

	d.SetId(server.ID)
	if _, ok := d.GetOk("owner_id"); !ok {
		d.Set("owner_id", server.OwnerID)
	}
	d.Set("region", server.Region)
	d.Set("icon_hash", server.Icon)
	d.Set("splash_hash", server.Splash)

	var roleMap []map[string]interface{}
	for _, role := range server.Roles {
		roleMap = append(roleMap, map[string]interface{}{
			"name":        role.Name,
			"permissions": role.Permissions,
			"color":       role.Color,
			"hoist":       role.Hoist,
			"mentionable": role.Mentionable,
			"position":    role.Position,
			"managed":     role.Managed,
			"id":          role.ID,
		})
	}
	d.Set("roles", roleMap)

	return diags
}

func resourceServerManagedCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*Context).Session

	serverIdInterface, ok := d.GetOk("server_id")
	if !ok {
		return diag.Errorf("Error: server_id must be set")
	}
	serverId, ok := serverIdInterface.(string)
	if !ok {
		return diag.Errorf("Error: server_id must be a string")
	}

	d.SetId(serverId)

	server, err := client.Guild(serverId, discordgo.WithContext(ctx))
	if err != nil {
		return diag.Errorf("Error fetching server: %s", err.Error())
	}
	if diags := validateManagedServerCommunityChannels(ctx, client, server, d); diags != nil {
		return diags
	}

	guildParams, edit, err := buildServerMutableGuildParams(d, server, true)
	if err != nil {
		return diag.FromErr(err)
	}

	if ownerID, ok := d.GetOk("owner_id"); ok {
		guildParams.OwnerID = ownerID.(string)
		edit = true
	}

	if edit {
		if _, err := editGuild(ctx, client, server, guildParams, edit, d, true); err != nil {
			return diag.Errorf("Failed to edit server: %s", err.Error())
		}
	}

	return resourceServerRead(ctx, d, m)
}

func resourceServerRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*Context).Session

	server, err := client.Guild(d.Id(), discordgo.WithContext(ctx))
	if err != nil {
		return diag.Errorf("Error fetching server: %s", err.Error())
	}

	d.Set("name", server.Name)
	d.Set("region", server.Region)
	d.Set("default_message_notifications", server.DefaultMessageNotifications)
	d.Set("afk_timeout", server.AfkTimeout)
	d.Set("icon_hash", server.Icon)
	d.Set("splash_hash", server.Splash)
	d.Set("description", server.Description)
	d.Set("preferred_locale", string(server.PreferredLocale))
	d.Set("rules_channel_id", server.RulesChannelID)
	d.Set("public_updates_channel_id", server.PublicUpdatesChannelID)
	d.Set("community_enabled", hasGuildFeature(server.Features, discordgo.GuildFeatureCommunity))
	d.Set("verification_level", server.VerificationLevel)
	d.Set("default_message_notifications", server.DefaultMessageNotifications)
	d.Set("explicit_content_filter", server.ExplicitContentFilter)
	if server.AfkChannelID != "" {
		d.Set("afk_channel_id", server.AfkChannelID)
	}

	if d.Get("owner_id").(string) != "" && server.OwnerID != "" {
		d.Set("owner_id", server.OwnerID)
	}
	roleMap := make([]map[string]interface{}, 0, len(server.Roles))
	for _, role := range server.Roles {
		roleMap = append(roleMap, map[string]interface{}{
			"name":        role.Name,
			"permissions": role.Permissions,
			"color":       role.Color,
			"hoist":       role.Hoist,
			"mentionable": role.Mentionable,
			"position":    role.Position,
			"managed":     role.Managed,
			"id":          role.ID,
		})
	}
	d.Set("roles", roleMap)
	return diags
}

func resourceServerUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*Context).Session

	server, err := client.Guild(d.Id(), discordgo.WithContext(ctx))
	if err != nil {
		return diag.Errorf("Error fetching server: %s", err.Error())
	}
	if diags := validateManagedServerCommunityChannels(ctx, client, server, d); diags != nil {
		return diags
	}

	guildParams, edit, err := buildServerMutableGuildParams(d, server, false)
	if err != nil {
		return diag.FromErr(err)
	}

	ownerId, hasOwner := d.GetOk("owner_id")
	if d.HasChange("owner_id") {
		if hasOwner {
			guildParams.OwnerID = ownerId.(string)
			edit = true
		}
	}

	if edit {
		if _, err = editGuild(ctx, client, server, guildParams, edit, d, false); err != nil {
			return diag.Errorf("Failed to edit server: %s", err.Error())
		}
	}

	return diags
}

func validateManagedServerCommunityChannels(ctx context.Context, client *discordgo.Session, server *discordgo.Guild, d *schema.ResourceData) diag.Diagnostics {
	fields := []string{"rules_channel_id", "public_updates_channel_id"}
	for _, field := range fields {
		channelID := d.Get(field).(string)
		if err := validateManagedServerCommunityChannel(ctx, client, server.ID, field, channelID); err != nil {
			if shouldTolerateManagedServerChannelValidationError(err, server, field, channelID) {
				continue
			}
			return diag.FromErr(err)
		}
	}

	return nil
}

func shouldTolerateManagedServerChannelValidationError(err error, server *discordgo.Guild, field string, channelID string) bool {
	var restErr *discordgo.RESTError
	if !errors.As(err, &restErr) || restErr.Message == nil || restErr.Message.Code != discordgo.ErrCodeMissingAccess {
		return false
	}

	switch field {
	case "rules_channel_id":
		return server.RulesChannelID == channelID
	case "public_updates_channel_id":
		return server.PublicUpdatesChannelID == channelID
	default:
		return false
	}
}

func resourceServerDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	client := m.(*Context).Session

	if err := client.GuildDelete(d.Id(), discordgo.WithContext(ctx)); err != nil {
		return diag.Errorf("Failed to delete server: %s", err)
	}

	return diags
}

func resourceServerManagedDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	// noop

	return diags
}
