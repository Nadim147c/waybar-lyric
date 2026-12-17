package importcmd

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/Nadim147c/waybar-lyric/internal/lyric"
	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/formats/lrc"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/formats/ttml"
	"github.com/Nadim147c/waybar-lyric/pkg/libLyrics/models"
	"github.com/godbus/dbus/v5"
	"github.com/spf13/cobra"
)

var format = "lrc"

func init() {
	Command.Flags().StringVarP(&format, "format", "f", format, "Lyrics file format (lrc or ttml)")
}

// Command is the track skipper command.
var Command = &cobra.Command{
	Use: "import",
	Example: `
  # Import as lyrics for current track
  waybar-lyric import /path/to/lyrics.lrc

  # Download and import a lyrics
  waybar-lyric import <(curl url://to/my/song/lyrics)
  `,
	Short: "Manually import lyrics for current",
	Args:  cobra.ExactArgs(1),

	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		conn, err := dbus.SessionBus()
		if err != nil {
			return fmt.Errorf("failed to create dbus connection: %w", err)
		}
		slog.Debug("Created dbus session bus")

		mp, err := player.Select(conn)
		if err != nil {
			return fmt.Errorf("failed to select player: %w", err)
		}

		info, err := player.Parse(mp)
		if err != nil {
			return fmt.Errorf("failed to parse player information: %w", err)
		}

		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()

		var lines models.Lines
		switch format {
		case "lrc":
			lines, err = lrc.Parse(f)
			if err != nil {
				return err
			}
		case "ttml":
			lines, err = ttml.Parse(f)
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown lyrics format: %v", format)
		}

		m := models.Lyrics{
			Metadata:   models.NewMetadata(info),
			LastUpdate: time.Now(),
			Score:      1,
			Lines:      lines,
		}

		return lyric.Store.Save(info.ID, m)
	},
}
