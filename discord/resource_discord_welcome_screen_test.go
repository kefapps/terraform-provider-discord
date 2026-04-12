package discord

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceDiscordWelcomeScreen(t *testing.T) {
	testServerID := os.Getenv("DISCORD_TEST_SERVER_ID")
	if testServerID == "" {
		t.Skip("DISCORD_TEST_SERVER_ID envvar must be set for acceptance tests")
	}

	name := "discord_welcome_screen.example"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccCommunityServerPreCheck(t, testServerID)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordWelcomeScreenEnabled(testServerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "server_id", testServerID),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "description", "Welcome to the Terraform acceptance sandbox"),
					resource.TestCheckResourceAttr(name, "welcome_channel.#", "2"),
					resource.TestCheckResourceAttr(name, "welcome_channel.0.description", "Read the beta rules first"),
					resource.TestCheckResourceAttr(name, "welcome_channel.0.emoji_name", "📘"),
					resource.TestCheckResourceAttr(name, "welcome_channel.1.description", "Report product bugs and blockers"),
					resource.TestCheckResourceAttr(name, "welcome_channel.1.emoji_name", "🐛"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccResourceDiscordWelcomeScreenDisabled(testServerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "enabled", "false"),
					resource.TestCheckResourceAttr(name, "description", "Hidden while the beta is paused"),
					resource.TestCheckResourceAttr(name, "welcome_channel.#", "0"),
				),
			},
		},
	})
}

func testAccResourceDiscordWelcomeScreenEnabled(serverID string) string {
	return fmt.Sprintf(`
resource "discord_text_channel" "rules" {
  server_id                = "%[1]s"
  name                     = "tf-welcome-rules"
  sync_perms_with_category = false
}

resource "discord_text_channel" "bugs" {
  server_id                = "%[1]s"
  name                     = "tf-welcome-bugs"
  sync_perms_with_category = false
}

resource "discord_welcome_screen" "example" {
  server_id   = "%[1]s"
  enabled     = true
  description = "Welcome to the Terraform acceptance sandbox"

  welcome_channel {
    channel_id   = discord_text_channel.rules.id
    description  = "Read the beta rules first"
    emoji_name   = "📘"
  }

  welcome_channel {
    channel_id   = discord_text_channel.bugs.id
    description  = "Report product bugs and blockers"
    emoji_name   = "🐛"
  }
}`, serverID)
}

func testAccResourceDiscordWelcomeScreenDisabled(serverID string) string {
	return fmt.Sprintf(`
resource "discord_welcome_screen" "example" {
  server_id   = "%[1]s"
  enabled     = false
  description = "Hidden while the beta is paused"
}`, serverID)
}
