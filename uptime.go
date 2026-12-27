package main

import (
	"fmt"
	"os"
	"time"

	"github.com/go-chat-bot/bot"
	"github.com/nicklaw5/helix/v2"
)

func uptime(command *bot.Cmd) (msg string, err error) {

	client, err := helix.NewClient(&helix.Options{
		ClientID:     os.Getenv("GO_TWITCH_CLIENTID"),
		ClientSecret: os.Getenv("TWITCH_CLIENT_SECRET"),
	})
	if err != nil {
		msg = "Error creating twitch api client"
		return
	}

	authResp, err := client.RequestAppAccessToken([]string{"user:read:email"})
	if err != nil {
		msg = "Error getting twitch access token"
		return
	}

	// Set the access token on the client
	client.SetAppAccessToken(authResp.Data.AccessToken)

	resp, err := client.GetStreams(&helix.StreamsParams{
		First:      1,
		UserLogins: []string{"bjorn_248"},
	})
	if err != nil {
		msg = "Error retrieving stream information from twitch API"
		return
	}

	return uptimeMessage(resp.Data.Streams, time.Now()), nil
}

func uptimeMessage(streams []helix.Stream, now time.Time) string {
	if len(streams) == 0 {
		return "Stream is currently offline"
	}

	streamUptime := now.Sub(streams[0].StartedAt)
	return fmt.Sprintf("Stream Uptime: %s\n", streamUptime.Truncate(time.Second))
}

func init() {
	bot.RegisterCommand(
		"uptime",
		"Returns the Channel Uptime",
		"",
		uptime)
}
