package discord

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceDiscordRole(t *testing.T) {
	testServerID := os.Getenv("DISCORD_TEST_SERVER_ID")
	if testServerID == "" {
		t.Skip("DISCORD_TEST_SERVER_ID envvar must be set for acceptance tests")
	}
	name := "discord_role.example"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordRole(testServerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "server_id", testServerID),
					resource.TestCheckResourceAttr(name, "name", "terraform-test-role"),
					resource.TestCheckResourceAttr(name, "color", "65280"),
					resource.TestCheckResourceAttr(name, "hoist", "true"),
					resource.TestCheckResourceAttr(name, "mentionable", "true"),
					resource.TestCheckResourceAttr(name, "permissions", "1024"),
					resource.TestCheckResourceAttrSet(name, "position"),
				),
			},
		},
	})
}

func TestAccResourceDiscordRoleOrdering(t *testing.T) {
	testServerID := os.Getenv("DISCORD_TEST_SERVER_ID")
	if testServerID == "" {
		t.Skip("DISCORD_TEST_SERVER_ID envvar must be set for acceptance tests")
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceDiscordRoleOrdering(testServerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("discord_role.moderator", "position", "1"),
					resource.TestCheckResourceAttr("discord_role.core_team", "position", "2"),
					resource.TestCheckResourceAttr("discord_role.moderator", "permissions", "0"),
					resource.TestCheckResourceAttr("discord_role.core_team", "permissions", "0"),
				),
			},
		},
	})
}

func testAccResourceDiscordRole(channelID string) string {
	return fmt.Sprintf(`
    data "discord_color" "green" {
    	hex = "#00ff00"
	}

	resource "discord_role" "example" {
		server_id = "%[1]s"
        name = "terraform-test-role"
        color = data.discord_color.green.dec
        hoist = true
  	    mentionable = true
        permissions = 1024
	}`, channelID)
}

func testAccResourceDiscordRoleOrdering(serverID string) string {
	return fmt.Sprintf(`
	resource "discord_role" "moderator" {
		server_id   = "%[1]s"
		name        = "terraform-test-role-moderator"
		permissions = 0
		position    = 1
	}

	resource "discord_role" "core_team" {
		server_id   = "%[1]s"
		name        = "terraform-test-role-core-team"
		permissions = 0
		position    = 2

		depends_on = [discord_role.moderator]
	}`, serverID)
}
