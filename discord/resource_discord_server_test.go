package discord

import (
	"os"
	"reflect"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAccResourceDiscordServer(t *testing.T) {
	name := "discord_server.example"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordServer,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "example"),
					resource.TestCheckResourceAttrSet(name, "region"),
					resource.TestCheckResourceAttr(name, "default_message_notifications", "0"),
					resource.TestCheckResourceAttr(name, "verification_level", "0"),
					resource.TestCheckResourceAttr(name, "explicit_content_filter", "0"),
					resource.TestCheckResourceAttr(name, "afk_timeout", "300"),
					resource.TestCheckResourceAttrSet(name, "owner_id"),
					resource.TestCheckResourceAttr(name, "roles.#", "1"),
					resource.TestCheckResourceAttrSet(name, "roles.0.id"),
				),
			},
		},
	})
}

func TestAccResourceDiscordManagedServerCommunity(t *testing.T) {
	testServerID := os.Getenv("DISCORD_TEST_SERVER_ID")
	if testServerID == "" {
		t.Skip("DISCORD_TEST_SERVER_ID envvar must be set for acceptance tests")
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccCommunityServerPreCheck(t, testServerID)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordManagedServerCommunity(t, testServerID, "Managed server acceptance"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("discord_managed_server.community", "server_id", testServerID),
					resource.TestCheckResourceAttr("discord_managed_server.community", "community_enabled", "true"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "description", "Managed server acceptance"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "preferred_locale", "en-US"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "verification_level", "1"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "default_message_notifications", "1"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "explicit_content_filter", "2"),
				),
			},
			{
				Config:   testAccResourceDiscordManagedServerCommunity(t, testServerID, "Managed server acceptance"),
				PlanOnly: true,
			},
			{
				Config: testAccResourceDiscordManagedServerCommunity(t, testServerID, "Managed server acceptance updated"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("discord_managed_server.community", "server_id", testServerID),
					resource.TestCheckResourceAttr("discord_managed_server.community", "community_enabled", "true"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "description", "Managed server acceptance updated"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "preferred_locale", "en-US"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "verification_level", "1"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "default_message_notifications", "1"),
					resource.TestCheckResourceAttr("discord_managed_server.community", "explicit_content_filter", "2"),
				),
			},
			{
				Config:   testAccResourceDiscordManagedServerCommunity(t, testServerID, "Managed server acceptance updated"),
				PlanOnly: true,
			},
		},
	})
}

func TestBuildServerMutableGuildParamsIncludesCommunityFields(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":                     "server-123",
		"description":                   "Community beta sandbox",
		"preferred_locale":              "en-US",
		"rules_channel_id":              "rules-123",
		"public_updates_channel_id":     "updates-123",
		"premium_progress_bar_enabled":  true,
		"community_enabled":             true,
		"default_message_notifications": 1,
		"explicit_content_filter":       2,
		"verification_level":            2,
		"afk_timeout":                   300,
	})

	params, edit, err := buildServerMutableGuildParams(data, &discordgo.Guild{
		Features: []discordgo.GuildFeature{discordgo.GuildFeatureAnimatedBanner},
	}, true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !edit {
		t.Fatal("expected edit to be true")
	}
	if params.Description != "Community beta sandbox" {
		t.Fatalf("expected description to be mapped, got %q", params.Description)
	}
	if params.PreferredLocale != discordgo.Locale("en-US") {
		t.Fatalf("expected preferred locale to be mapped, got %q", params.PreferredLocale)
	}
	if params.RulesChannelID != "rules-123" {
		t.Fatalf("expected rules_channel_id to be mapped, got %q", params.RulesChannelID)
	}
	if params.PublicUpdatesChannelID != "updates-123" {
		t.Fatalf("expected public_updates_channel_id to be mapped, got %q", params.PublicUpdatesChannelID)
	}
	if params.PremiumProgressBarEnabled == nil || !*params.PremiumProgressBarEnabled {
		t.Fatal("expected premium_progress_bar_enabled to be true")
	}
	expectedFeatures := []discordgo.GuildFeature{
		discordgo.GuildFeatureAnimatedBanner,
		discordgo.GuildFeatureCommunity,
	}
	if !reflect.DeepEqual(params.Features, expectedFeatures) {
		t.Fatalf("expected features %v, got %v", expectedFeatures, params.Features)
	}
}

func TestBuildServerMutableGuildParamsRequiresCommunityBindings(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":         "server-123",
		"community_enabled": true,
	})

	_, _, err := buildServerMutableGuildParams(data, &discordgo.Guild{}, true)
	if err == nil {
		t.Fatal("expected an error when community_enabled is set without channel bindings")
	}
}

func TestShouldUseCommunityBootstrapTwoPhase(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":                 "server-123",
		"community_enabled":         true,
		"rules_channel_id":          "rules-123",
		"public_updates_channel_id": "updates-123",
	})

	if !shouldUseCommunityBootstrapTwoPhase(data, &discordgo.Guild{}, true) {
		t.Fatal("expected Community bootstrap to use two phases when enabling Community on a non-Community server")
	}
	if shouldUseCommunityBootstrapTwoPhase(data, &discordgo.Guild{
		Features: []discordgo.GuildFeature{discordgo.GuildFeatureCommunity},
	}, true) {
		t.Fatal("did not expect Community bootstrap two-phase for an already Community server")
	}
}

func TestBuildCommunityBootstrapGuildParamsSplitsRemainingMutableFields(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":                     "server-123",
		"description":                   "Community test server",
		"preferred_locale":              "en-US",
		"rules_channel_id":              "rules-123",
		"public_updates_channel_id":     "updates-123",
		"premium_progress_bar_enabled":  true,
		"community_enabled":             true,
		"default_message_notifications": 1,
		"explicit_content_filter":       2,
		"verification_level":            2,
		"afk_timeout":                   300,
	})
	server := &discordgo.Guild{
		Features: []discordgo.GuildFeature{discordgo.GuildFeatureAnimatedBanner},
	}

	params, edit, err := buildServerMutableGuildParams(data, server, true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !edit {
		t.Fatal("expected edit to be true")
	}

	bootstrapParams := buildCommunityBootstrapGuildParams(data, server)
	if bootstrapParams.RulesChannelID != "rules-123" {
		t.Fatalf("expected bootstrap rules channel, got %q", bootstrapParams.RulesChannelID)
	}
	if bootstrapParams.PublicUpdatesChannelID != "updates-123" {
		t.Fatalf("expected bootstrap public updates channel, got %q", bootstrapParams.PublicUpdatesChannelID)
	}
	if bootstrapParams.Description != "" || bootstrapParams.PreferredLocale != "" {
		t.Fatal("expected bootstrap params to exclude non-Community mutable fields")
	}
	expectedFeatures := []discordgo.GuildFeature{
		discordgo.GuildFeatureAnimatedBanner,
		discordgo.GuildFeatureCommunity,
	}
	if !reflect.DeepEqual(bootstrapParams.Features, expectedFeatures) {
		t.Fatalf("expected bootstrap features %v, got %v", expectedFeatures, bootstrapParams.Features)
	}

	postBootstrapParams, postBootstrapEdit := buildPostCommunityBootstrapGuildParams(params, data, true)
	if !postBootstrapEdit {
		t.Fatal("expected post-bootstrap edit to include remaining mutable fields")
	}
	if len(postBootstrapParams.Features) != 0 {
		t.Fatalf("expected post-bootstrap params to exclude features, got %v", postBootstrapParams.Features)
	}
	if postBootstrapParams.RulesChannelID != "" || postBootstrapParams.PublicUpdatesChannelID != "" {
		t.Fatal("expected post-bootstrap params to exclude Community binding channels")
	}
	if postBootstrapParams.Description != "Community test server" {
		t.Fatalf("expected post-bootstrap description, got %q", postBootstrapParams.Description)
	}
	if postBootstrapParams.PreferredLocale != "en-US" {
		t.Fatalf("expected post-bootstrap preferred locale, got %q", postBootstrapParams.PreferredLocale)
	}
	if postBootstrapParams.PremiumProgressBarEnabled == nil || !*postBootstrapParams.PremiumProgressBarEnabled {
		t.Fatal("expected post-bootstrap premium progress bar flag")
	}
}

func TestPostCommunityBootstrapEditRequiredPreservesZeroValuedChanges(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":                     "server-123",
		"community_enabled":             true,
		"default_message_notifications": 1,
	})
	if err := data.Set("default_message_notifications", 0); err != nil {
		t.Fatalf("failed to reset default_message_notifications: %v", err)
	}

	if !postCommunityBootstrapEditRequired(data, false) {
		t.Fatal("expected zero-valued changed fields to still require a post-bootstrap edit")
	}
}

func TestBuildPostCommunityBootstrapPayloadPreservesZeroValuedChanges(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceDiscordManagedServer().Schema, map[string]interface{}{
		"server_id":                     "server-123",
		"community_enabled":             true,
		"default_message_notifications": 1,
		"explicit_content_filter":       2,
	})
	if err := data.Set("default_message_notifications", 0); err != nil {
		t.Fatalf("failed to reset default_message_notifications: %v", err)
	}
	if err := data.Set("explicit_content_filter", 0); err != nil {
		t.Fatalf("failed to reset explicit_content_filter: %v", err)
	}

	params := &discordgo.GuildParams{
		Features:               []discordgo.GuildFeature{discordgo.GuildFeatureCommunity},
		RulesChannelID:         "rules-123",
		PublicUpdatesChannelID: "updates-123",
	}
	postBootstrapParams, postBootstrapEdit := buildPostCommunityBootstrapGuildParams(params, data, false)
	if !postBootstrapEdit {
		t.Fatal("expected zero-valued changed fields to require a post-bootstrap edit")
	}

	payload, err := buildPostCommunityBootstrapPayload(postBootstrapParams, data, false)
	if err != nil {
		t.Fatalf("expected post-bootstrap payload, got error: %v", err)
	}
	if got := payload["default_message_notifications"]; got != 0 {
		t.Fatalf("expected default_message_notifications=0 in payload, got %#v", got)
	}
	if got := payload["explicit_content_filter"]; got != 0 {
		t.Fatalf("expected explicit_content_filter=0 in payload, got %#v", got)
	}
	if _, ok := payload["features"]; ok {
		t.Fatal("expected post-bootstrap payload to exclude features")
	}
	if _, ok := payload["rules_channel_id"]; ok {
		t.Fatal("expected post-bootstrap payload to exclude rules_channel_id")
	}
	if _, ok := payload["public_updates_channel_id"]; ok {
		t.Fatal("expected post-bootstrap payload to exclude public_updates_channel_id")
	}
}

func testAccCommunityServerPreCheck(t *testing.T, serverID string) {
	ctx, err := (&Config{Token: "Bot " + os.Getenv("DISCORD_TOKEN")}).Client("acceptance")
	if err != nil {
		t.Fatalf("failed to build Discord client for community precheck: %v", err)
	}

	guild, err := ctx.Session.Guild(serverID, discordgo.WithContext(t.Context()))
	if err != nil {
		t.Fatalf("failed to fetch community sandbox %s: %v", serverID, err)
	}

	if !hasGuildFeature(guild.Features, discordgo.GuildFeatureCommunity) {
		t.Skip("DISCORD_TEST_SERVER_ID must already be a Community server; Discord rejects community conversion through bot tokens with Missing Access")
	}
}

func testAccResourceDiscordManagedServerCommunity(t *testing.T, serverID string, description string) string {
	ctx, err := (&Config{Token: "Bot " + os.Getenv("DISCORD_TOKEN")}).Client("acceptance")
	if err != nil {
		t.Fatalf("failed to build Discord client for managed server acceptance: %v", err)
	}

	guild, err := ctx.Session.Guild(serverID, discordgo.WithContext(t.Context()))
	if err != nil {
		t.Fatalf("failed to fetch guild %s for managed server acceptance: %v", serverID, err)
	}
	if guild.RulesChannelID == "" || guild.PublicUpdatesChannelID == "" {
		t.Fatalf("community sandbox %s must expose rules_channel_id and public_updates_channel_id", serverID)
	}

	return `
resource "discord_managed_server" "community" {
  server_id                     = "` + serverID + `"
  community_enabled             = true
  description                   = "` + description + `"
  preferred_locale              = "en-US"
  verification_level            = 1
  default_message_notifications = 1
  explicit_content_filter       = 2
  rules_channel_id              = "` + guild.RulesChannelID + `"
  public_updates_channel_id     = "` + guild.PublicUpdatesChannelID + `"
}`
}

func TestMergeGuildFeaturesPreservesExisting(t *testing.T) {
	features := []discordgo.GuildFeature{
		discordgo.GuildFeatureAnimatedBanner,
		discordgo.GuildFeatureCommunity,
	}

	merged := mergeGuildFeatures(features, discordgo.GuildFeatureCommunity)
	if !reflect.DeepEqual(merged, features) {
		t.Fatalf("expected features to remain unchanged, got %v", merged)
	}
}

const testAccResourceDiscordServer = `
resource "discord_server" "example" {
  name = "example"
}
`
