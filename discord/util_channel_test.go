package discord

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestGetTextChannelType(t *testing.T) {
	params := []struct {
		id     uint
		chType string
		isHit  bool
	}{
		{id: 0, chType: "text", isHit: true},
		{id: 2, chType: "voice", isHit: true},
		{id: 4, chType: "category", isHit: true},
		{id: 5, chType: "news", isHit: true},
		{id: 6, chType: "store", isHit: true},
		{id: 10, chType: "text", isHit: false},
		{id: 100, chType: "text", isHit: false},
	}

	for _, p := range params {
		chType := discordgo.ChannelType(p.id)
		resChType, resIsHit := getTextChannelType(chType)
		if p.chType != resChType {
			t.Errorf("id: %v - chType Error: ex: %v, ac: %v", p.id, p.chType, resChType)
		}
		if p.isHit != resIsHit {
			t.Errorf("id: %v - isHit Error: ex: %v, ac: %v", p.id, p.isHit, resIsHit)
		}
	}
}

func TestGetDiscordChannelType(t *testing.T) {
	params := []struct {
		name   string
		chType uint
		isHit  bool
	}{
		{name: "text", chType: 0, isHit: true},
		{name: "voice", chType: 2, isHit: true},
		{name: "category", chType: 4, isHit: true},
		{name: "news", chType: 5, isHit: true},
		{name: "store", chType: 6, isHit: true},
		{name: "lorem", chType: 0, isHit: false},
		{name: "pesudo", chType: 0, isHit: false},
	}

	for _, p := range params {
		resChType, resIsHit := getDiscordChannelType(p.name)
		if p.chType != uint(resChType) {
			t.Errorf("id: %v - chType Error: ex: %v, ac: %v", p.name, p.chType, resChType)
		}
		if p.isHit != resIsHit {
			t.Errorf("id: %v - isHit Error: ex: %v, ac: %v", p.name, p.isHit, resIsHit)
		}
	}
}

func TestIsManagedServerCommunityChannelType(t *testing.T) {
	cases := []struct {
		name        string
		channelType discordgo.ChannelType
		want        bool
	}{
		{name: "text", channelType: discordgo.ChannelTypeGuildText, want: true},
		{name: "news", channelType: discordgo.ChannelTypeGuildNews, want: true},
		{name: "forum", channelType: discordgo.ChannelTypeGuildForum, want: false},
		{name: "voice", channelType: discordgo.ChannelTypeGuildVoice, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isManagedServerCommunityChannelType(tc.channelType); got != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}
