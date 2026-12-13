//go:build linux

package libLiveLyrics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Nadim147c/go-mpris"
	"github.com/Nadim147c/waybar-lyric/internal/lyric"
	"github.com/Nadim147c/waybar-lyric/internal/player"
	"github.com/godbus/dbus/v5"
)

// Run monitors the preferred MPRIS player and sends structured current-lyric
// updates. The channel is closed when Run returns. Sending is non-blocking: if
// the receiver falls behind, queued updates are replaced with the newest one.
// Run blocks until ctx is canceled or a setup error occurs, so call it in a
// goroutine when consuming updates from the same goroutine. The caller must
// not close updates.
func (c *Client) Run(ctx context.Context, updates chan LiveLyric) error {
	if c == nil {
		return errors.New("client is nil")
	}
	if updates == nil {
		return errors.New("updates channel is nil")
	}
	defer close(updates)
	if err := ctx.Err(); err != nil {
		return err
	}

	conn, err := dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("create dbus connection: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Warn("Failed to close dbus connection", "error", err)
		}
	}()

	signals := make(chan *dbus.Signal, 1)
	if err := mpris.OnSignal(conn, signals); err != nil {
		return fmt.Errorf("subscribe to MPRIS signals: %w", err)
	}

	ticker := time.NewTicker(c.options.UpdateInterval)
	defer ticker.Stop()

	var (
		mprisPlayer     *mpris.Player
		info            *player.Metadata
		lastUpdate      time.Time
		lastServerPos   time.Duration
		lastServerFetch time.Time
		estimatedPos    time.Duration
		lastTrackID     string
		last            *LiveLyrics
	)

	emit := func(update LiveLyrics) (bool, bool) {
		if update.Is(last, c.options.Detailed) {
			return false, true
		}
		if !sendLatest(ctx, updates, update) {
			return false, ctx.Err() == nil
		}
		copy := update
		last = &copy
		return true, true
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-signals:
		case <-ticker.C:
			if mprisPlayer != nil && time.Since(lastUpdate) <= 2*time.Second {
				continue
			}
		}

		lastUpdate = time.Now()
		mprisPlayer, err = player.SelectWithList(conn, c.options.PlayerList)
		if err != nil {
			slog.Debug("Failed to select player", "error", err)
			if info != nil {
				emit(LiveLyrics{})
			}
			mprisPlayer = nil
			info = nil
			continue
		}

		info, err = player.Parse(mprisPlayer)
		if err != nil {
			slog.Error("Failed to parse dbus mpris metadata", "error", err)
			emit(LiveLyrics{})
			info = nil
			continue
		}
		if info.ID != lastTrackID {
			lastServerPos = 0
			lastServerFetch = time.Time{}
			estimatedPos = 0
			lastTrackID = info.ID
		}

		slog.Debug(
			"PlayerInfo",
			"id", info.ID,
			"title", info.Title,
			"artist", info.Artist,
			"album", info.Album,
			"position", info.Position.String(),
			"length", info.Length.String(),
		)

		if info.Status == mpris.PlaybackStopped {
			slog.Info("Player is stopped")
			emit(LiveLyrics{})
			continue
		}

		track := fromInternalMetadata(info)
		cachedLyrics, err := lyric.Store.Load(info.ID, false)
		var lyrics Lyrics
		if err == nil {
			lyrics = fromInternalLyrics(cachedLyrics)
		} else {
			getting := playerOutput(track, c.options)
			getting.Alt = "getting"
			getting.Class = append(getting.Class, "getting")
			if _, ok := emit(getting); !ok {
				return ctx.Err()
			}

			lyricsCtx, cancel := newTrackContext(ctx, info.ID, mprisPlayer, c.options.UpdateInterval)
			lyrics, err = c.FetchLyrics(lyricsCtx, track)
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				var scoreErr *LyricsMatchScoreError
				if errors.Is(err, ErrLyricsNotFound) ||
					errors.Is(err, ErrLyricsNotSynced) ||
					errors.As(err, &scoreErr) {
					slog.Info("Lyrics not available", "reason", err)
				} else {
					slog.Error("Failed to get lyrics", "error", err)
				}
			}
		}

		lyrics.Metadata = &track
		if err != nil || len(lyrics.Lines) == 0 {
			noLyrics := playerOutput(track, c.options)
			noLyrics.Alt = "no_lyric"
			if _, ok := emit(noLyrics); !ok {
				return ctx.Err()
			}
			continue
		}

		if err := info.UpdatePosition(mprisPlayer); err != nil {
			slog.Error("Failed to update position", "error", err)
			continue
		}

		now := time.Now()
		serverPos := info.Position
		if info.Status == mpris.PlaybackPlaying {
			if serverPos != lastServerPos {
				lastServerPos = serverPos
				lastServerFetch = now
				estimatedPos = serverPos
			} else if !lastServerFetch.IsZero() {
				estimatedPos = serverPos + now.Sub(lastServerFetch)
			} else {
				lastServerFetch = now
				estimatedPos = serverPos
			}
		} else {
			lastServerPos = serverPos
			lastServerFetch = now
			estimatedPos = serverPos
		}

		info.Position = estimatedPos
		track.Position = estimatedPos
		track.Status = string(info.Status)
		lyrics.Metadata = &track

		index := 0
		for i, line := range lyrics.Lines {
			if info.Position <= line.Timestamp {
				break
			}
			index = i
		}
		currentLine := lyrics.Lines[index]

		update := c.Render(track, lyrics)
		changed, ok := emit(update)
		if !ok {
			return ctx.Err()
		}
		if changed {
			slog.Info(
				"Lyrics",
				"line", currentLine.Text,
				"line-time", currentLine.Timestamp.String(),
				"position", info.Position.String(),
			)
		}
	}
}

func sendLatest(ctx context.Context, updates chan LiveLyric, update LiveLyric) bool {
	select {
	case <-ctx.Done():
		return false
	case updates <- update:
		return true
	default:
	}

	for {
		select {
		case <-updates:
		default:
			goto drained
		}
	}

drained:
	select {
	case <-ctx.Done():
		return false
	case updates <- update:
		return true
	default:
		return false
	}
}

func newTrackContext(parent context.Context, id string, current *mpris.Player, interval time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				info, err := player.Parse(current)
				if err == nil && info.ID != id {
					cancel()
					return
				}
			}
		}
	}()
	return ctx, cancel
}
