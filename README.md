<h1 align="center">Waybar Lyric</h1>
<h3 align="center">A waybar module for song lyrics</h3>

<h1 align="center">
<a href="https://github.com/Nadim147c/waybar-lyric/blob/main/LICENSE">
  <img src="https://github.com/Nadim147c/waybar-lyric/raw/main/example/waybar/screenshot.png">
</a>
<a href="https://pkg.go.dev/github.com/Nadim147c/waybar-lyric">
<img src="https://img.shields.io/github/go-mod/go-version/Nadim147c/waybar-lyric?style=for-the-badge&logo=go&labelColor=11140F&color=BBE9AA">
</a>
<a href="https://github.com/Nadim147c/waybar-lyric">
<img src="https://img.shields.io/github/stars/Nadim147c/waybar-lyric?style=for-the-badge&logo=github&labelColor=11140F&color=BBE9AA">
</a>
<a href="https://github.com/Nadim147c/waybar-lyric/blob/main/LICENSE">
<img src="https://img.shields.io/github/license/Nadim147c/waybar-lyric?style=for-the-badge&logo=gplv3&labelColor=11140F&color=BBE9AA">
</a>
<a href="https://github.com/Nadim147c/waybar-lyric/commits">
<img src="https://img.shields.io/github/last-commit/Nadim147c/waybar-lyric?style=for-the-badge&logo=git&labelColor=11140F&color=BBE9AA">
</a>
</h1>

> [!IMPORTANT]
> 🔥 Found this useful? A quick star goes a long way.

## Description

`waybar-lyric` fetches and displays real-time lyrics on your Waybar. It provides a
scrolling lyrics display that syncs with your currently playing music, enhancing your
desktop music experience. Checkout the [Example](./example/waybar/) waybar
configuration.

## Supported Players

`waybar-lyric` will work with any player that has `xesam:album` and `xesam:artist`
metadata.

> Run `playerctl metadata -a` to check if your player has those metadata.

I've test these following player:

- [Spotify](https://spotify.com)
- [Pear-Desktop](https://github.com/pear-devs/pear-desktop)
- [Amarok](https://amarok.kde.org/)
- [Amberol](https://apps.gnome.org/en/Amberol/)
- [TauonMB](https://tauonmusicbox.rocks/)
- Firefox (Specific domains)
  - `open.spotify.com`
  - `music.youtube.com`

## Features

- Real-time display of the current song's lyrics
- Click to toggle play/pause
- Smart caching system:
  - Stores available lyrics locally to reduce API requests
  - Remembers songs without lyrics to prevent unnecessary API calls
- Custom waybar tooltip
- Configurable maximum text length
- Detailed logging options
- Profanity filter
  - Partial (`badword` -> `b*****d`)
  - Full (`badword` -> `*******`)

## Go library

The `libLiveLyrics` package exposes portable track/lyric types, format parsers,
and provider interfaces. On Linux, its MPRIS-backed client can monitor playback
and send structured current-line updates instead of requiring Waybar JSON:

```go
client, err := libLiveLyrics.NewClient(libLiveLyrics.Options{Detailed: true})
if err != nil {
    log.Fatal(err)
}

updates := make(chan libLiveLyrics.LiveLyric, 1)
go func() {
    if err := client.Run(ctx, updates); err != nil {
        log.Printf("lyrics runner stopped: %v", err)
    }
}()

for current := range updates {
    // Output to Waybar, or adapt to an application-specific type.
    if err := current.WriteJSON(os.Stdout); err != nil {
        log.Fatal(err)
    }
    appValue, err := libLiveLyrics.Convert[MyLyricType](current)
    _ = appValue
}
```

Custom providers implement `libLiveLyrics.Provider` or use
`libLiveLyrics.NewProvider`. Providers can be passed in `Options.Providers`.
Providers and format parsers are platform-agnostic. The playback `Client` and
its `Run` method require Linux, DBus, and MPRIS. On Linux, compiled Go plugins
can additionally export a `NewProvider` function with the exact signature
`func() libLiveLyrics.Provider`; load one with
`client.LoadProviderPlugin("/path/to/provider.so")`. Build plugins with the
same Go version and compatible dependencies as the host application. `Run`
closes the update channel on exit and replaces queued updates if its receiver
falls behind.

## Installation

### Prerequisites

- Any of the supported browser or player
- DBus connectivity
- [waybar](https://github.com/Alexays/Waybar)
- [go](https://go.dev/)

### Install

#### AUR

- Latest stable version

```bash
yay -S waybar-lyric
```

- The latest git commit:

```bash
yay -S waybar-lyric-git
```

#### Nixpkgs

- NixOS:

```nix
environment.systemPackages = [
  pkgs.waybar-lyric
];
```

- Home-Manager:

```nix
home.packages = [
  pkgs.waybar-lyric
];
```

- On Non NixOS:

```bash
# without flakes:
nix-env -iA nixpkgs.waybar-lyric
```

#### Manual

> You need GNU `make` and `install`

1. Build the waybar-lyric

```bash
git clone https://github.com/Nadim147c/waybar-lyric.git
cd waybar-lyric
make
```

2. Local install

```bash
make install PREFIX=$HOME/.local
```

3. Global install

```bash
sudo make install PREFIX=/usr
```

#### go install (Not recommended)

> Note: You have to make sure that `$GOPATH/bin/` in your system `PATH` before
> running waybar.

```bash
go install github.com/Nadim147c/waybar-lyric@latest
```

## Configuration

### Waybar Configuration

The recommended way to configure waybar-lyric is to generate the configuration
snippet using the built-in command:

```bash
waybar-lyric init
```

This will output the proper JSON configuration snippet that you can copy directly
into your Waybar `config.jsonc` file.

### Style Example

Add to your `style.css`:

```css
#custom-lyrics {
  color: #1db954;
  margin: 0 5px;
  padding: 0 10px;
}

#custom-lyrics.paused {
  color: #aaaaaa; /* Set custom color when paused */
}
```

## Troubleshooting

If you encounter issues:

1. Check that any of the supported browser is running is running and connected
1. Run with verbose logging

```bash
waybar-lyric -v --log-file=/tmp/waybar-lyric.log
```

3. Verify DBus connectivity with:

```bash
dbus-send --print-reply \
    --dest=org.mpris.MediaPlayer2.<player> \
    /org/mpris/MediaPlayer2 org.freedesktop.DBus.Properties.Get \
    string:org.mpris.MediaPlayer2.Player \
    string:PlaybackStatus
```

## Hacking

Contributions are welcome! Feel free to submit a Pull Request.

## License

This repository is licensed under [AGPL-3.0](./LICENSE).

### Thanks To

- [SimpMusic](https://github.com/maxrave-dev/SimpMusic) for lyrics API.
- [BetterLyrics](https://better-lyrics.boidu.dev/) for lyrics API.
- [YouLy+](./internal/lyric/provider/youlyplus/youlyplus.go) for lyrics API.
- [ArchiveTune](https://github.com/rukamori/ArchiveTune) and
  [vivi-music](https://github.com/vivizzz007/vivi-music) for providers
  implementations.
