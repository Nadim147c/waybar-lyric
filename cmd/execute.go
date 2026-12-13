package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/Nadim147c/waybar-lyric/internal/config"
	"github.com/Nadim147c/waybar-lyric/internal/waybar"
	"github.com/Nadim147c/waybar-lyric/libLiveLyrics"
	"github.com/spf13/cobra"
)

// Execute is the main function for lyrics.
func Execute(cmd *cobra.Command, _ []string) error {
	if !config.Quiet {
		fmt.Fprintln(os.Stderr, cmd.Version)
	}

	if config.PrintVersion {
		fmt.Fprint(os.Stderr, config.Version)
		return nil
	}

	client, err := libLiveLyrics.NewClient(libLiveLyrics.Options{
		Detailed:       config.Detailed,
		LyricOnly:      config.LyricOnly,
		NoTooltip:      config.NoTooltip,
		TooltipLines:   config.TooltipLines,
		TooltipColor:   config.TooltipColor,
		BreakTooltip:   config.BreakTooltip,
		MaxTextLength:  config.MaxTextLength,
		UpdateInterval: config.UpdateInterval,
		PlayerList:     config.PlayerList,
	})
	if err != nil {
		return fmt.Errorf("create lyrics client: %w", err)
	}

	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()

	updates := make(chan libLiveLyrics.LiveLyric, 1)
	runErr := make(chan error, 1)
	go func() {
		runErr <- client.Run(ctx, updates)
	}()

	var lastWaybar *waybar.Waybar
	for live := range updates {
		waybarValue, err := libLiveLyrics.Convert[waybar.Waybar](live)
		if err != nil {
			return fmt.Errorf("convert live lyrics to Waybar output: %w", err)
		}
		output := &waybarValue
		if live.IsZero() {
			output = waybar.Zero
		}
		if !output.Is(lastWaybar) {
			output.Encode()
			lastWaybar = output
		}
	}

	return <-runErr
}
