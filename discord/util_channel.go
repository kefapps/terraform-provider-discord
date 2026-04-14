package discord

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func getTextChannelType(channelType discordgo.ChannelType) (string, bool) {
	switch channelType {
	case 0:
		return "text", true
	case 2:
		return "voice", true
	case 4:
		return "category", true
	case 5:
		return "news", true
	case 6:
		return "store", true
	case 15:
		return "forum", true
	}

	return "text", false
}

func getDiscordChannelType(name string) (discordgo.ChannelType, bool) {
	switch name {
	case "text":
		return discordgo.ChannelTypeGuildText, true
	case "voice":
		return discordgo.ChannelTypeGuildVoice, true
	case "category":
		return discordgo.ChannelTypeGuildCategory, true
	case "news":
		return discordgo.ChannelTypeGuildNews, true
	case "store":
		return discordgo.ChannelTypeGuildStore, true
	case "forum":
		return discordgo.ChannelTypeGuildForum, true
	}

	return 0, false
}

func isTextCompatibleChannelType(channelType discordgo.ChannelType) bool {
	switch channelType {
	case discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews, discordgo.ChannelTypeGuildForum:
		return true
	default:
		return false
	}
}

func isManagedServerCommunityChannelType(channelType discordgo.ChannelType) bool {
	switch channelType {
	case discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews:
		return true
	default:
		return false
	}
}

func validateTextCompatibleChannel(ctx context.Context, client *discordgo.Session, serverID string, fieldName string, channelID string) error {
	if channelID == "" {
		return nil
	}

	channel, err := client.Channel(channelID, discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to fetch %s %s: %w", fieldName, channelID, err)
	}
	if channel.GuildID != serverID {
		return fmt.Errorf("%s %s does not belong to server %s", fieldName, channelID, serverID)
	}
	if !isTextCompatibleChannelType(channel.Type) {
		channelType, _ := getTextChannelType(channel.Type)
		return fmt.Errorf("%s %s references an unsupported %s channel; only text, news, and forum channels are allowed", fieldName, channelID, channelType)
	}

	return nil
}

func validateManagedServerCommunityChannel(ctx context.Context, client *discordgo.Session, serverID string, fieldName string, channelID string) error {
	if channelID == "" {
		return nil
	}

	channel, err := client.Channel(channelID, discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to fetch %s %s: %w; managed server Community bindings must reference channels visible to the bot", fieldName, channelID, err)
	}
	if channel.GuildID != serverID {
		return fmt.Errorf("%s %s does not belong to server %s", fieldName, channelID, serverID)
	}
	if !isManagedServerCommunityChannelType(channel.Type) {
		channelType, _ := getTextChannelType(channel.Type)
		return fmt.Errorf("%s %s references an unsupported %s channel; only text and news channels are allowed for Community server bindings", fieldName, channelID, channelType)
	}

	return nil
}

type Channel struct {
	ServerId  string
	ChannelId string
	Channel   *discordgo.Channel
}

func findChannelById(array []*discordgo.Channel, id string) *discordgo.Channel {
	for _, element := range array {
		if element.ID == id {
			return element
		}
	}

	return nil
}

func arePermissionsSynced(from *discordgo.Channel, to *discordgo.Channel) bool {
	for _, p1 := range from.PermissionOverwrites {
		cont := false
		for _, p2 := range to.PermissionOverwrites {
			if p1.ID == p2.ID && p1.Type == p2.Type && p1.Allow == p2.Allow && p1.Deny == p2.Deny {
				cont = true
				break
			}
		}
		if !cont {
			return false
		}
	}

	for _, p1 := range to.PermissionOverwrites {
		cont := false
		for _, p2 := range from.PermissionOverwrites {
			if p1.ID == p2.ID && p1.Type == p2.Type && p1.Allow == p2.Allow && p1.Deny == p2.Deny {
				cont = true
				break
			}
		}
		if !cont {
			return false
		}
	}

	return true
}

func syncChannelPermissions(c *discordgo.Session, ctx context.Context, from *discordgo.Channel, to *discordgo.Channel) error {
	for _, p := range to.PermissionOverwrites {
		if err := c.ChannelPermissionDelete(to.ID, p.ID); err != nil {
			return err
		}
	}

	for _, p := range from.PermissionOverwrites {
		if err := c.ChannelPermissionSet(to.ID, p.ID, discordgo.PermissionOverwriteTypeRole, p.Allow, p.Deny, discordgo.WithContext(ctx)); err != nil {
			return err
		}
	}

	return nil
}

func getDiscordChannelPermissionType(value string) (discordgo.PermissionOverwriteType, bool) {
	switch value {
	case "role":
		return discordgo.PermissionOverwriteTypeRole, true
	case "user":
		return discordgo.PermissionOverwriteTypeMember, true
	default:
		return 0, false
	}
}
