# Waybar Music

`waybar-music` is a utility designed to integrate music player information seamlessly into the Waybar status bar. It leverages the MPRIS D-Bus interface (Media Player Remote Interfacing Specification) to communicate with various media players (like Spotify, VLC, MPV, etc.) running on your system.

The project aims to provide a highly customizable and interactive module for Waybar, allowing users to:
- Display currently playing track information (artist, title, album, position).
- Control music playback directly from Waybar (play, pause, next, previous).
- Switch between different active media players.
- Customize the display format, symbols, and scrolling behavior.

It achieves this by:
1. Acting as a D-Bus client to monitor MPRIS-compatible media players.
2. Periodically querying player status and metadata.
3. Formatting this information into a JSON output that Waybar can consume.
4. Providing a mechanism to send commands back to the media players via D-Bus, triggered by Waybar's `on-click` or `on-scroll` events.

![screenshot](assets/screenshot1.jpg)

## Installation

To install the application, run the following command:

```bash
go install github.com/highercomve/waybar-music@latest
```

## Command-line Arguments

| Argument | Description | Default |
| --- | --- | --- |
| `--play <string>` | Play symbol/text to use. | `▶` |
| `--pause <string>`| Pause symbol/text to use. | `⏸` |
| `--separator <string>`| Separator string to use between artist, album, and title. | ` - ` |
| `--order <string>`| Element order. An extra "PLAYER" element is also available. | `SYMBOL:ARTIST:ALBUM:TITLE:POSITION` |
| `--autofocus` | Auto switch to currently playing music players. | `false` |
| `--position` | Show current position between brackets, e.g (04:50/05:00). | `false` |
| `--interpolate`| Interpolate track position (helpful for players that don't update regularly, e.g mpDris2). | `false` |
| `--replace`| replace existing waybar-music if found. When false, new instance will clone the original instances output. | `false` |
| `--send <string>`| send command to already runnning waybar-music instance. | |
| `--scroll-width <int>`| Max width for scrolling text. 0 to disable. | `0` |

### Send Commands

The `--send` argument accepts the following commands:
* `player-next`: Switch to the next available player.
* `player-prev`: Switch to the previous available player.
* `next`: Go to the next track.
* `prev`: Go to the previous track.
* `toggle`: Toggle between play and pause.
* `play`: Play the track.
* `pause`: Pause the track.
* `list`: List available players.


## Waybar Configuration

Add the following to your Waybar config file:

```json
"custom/waybar-music": {
        "return-type": "json",
        "exec": "waybar-music --position --autofocus --scroll-width --replace 50", 
        "on-click": "waybar-music --send toggle",
        "on-click-right": "waybar-music --send next",
        "on-scroll-up": "waybar-music --send next",
        "on-scroll-down": "waybar-music --send prev",
        "format": "{icon} {text}",
        "format-icons": {
                "playing": "⏸ ",
                "paused": " ",
                "stopped": "󰝚 ",
                "default": ""
        }
}
```

### Waybar Configuration Explained

* `"return-type": "json"`: This is required for Waybar to understand the output of `waybar-music`.
* `"exec": "waybar-music --position --autofocus --scroll-width 50"`: This command is executed by Waybar to get the music information.
  * `--position`: Shows the current track position.
  * `--autofocus`: Automatically switches to the currently playing music player.
  * `--scroll-width 50`: Sets the maximum width for scrolling text to 50 characters.
* `"on-click": "waybar-music --send toggle"`: When you left-click the Waybar module, it will send the `toggle` command to `waybar-music`, which will play or pause the music.
* `"on-click-right": "waybar-music --send next"`: When you right-click the Waybar module, it will send the `next` command to `waybar-music`, which will skip to the next track.
* `"on-scroll-up": "waybar-music --send next"`: When you scroll up on the Waybar module, it will send the `next` command to `waybar-music`.
* `"on-scroll-down": "waybar-music --send prev"`: When you scroll down on the Waybar module, it will send the `prev` command to `waybar-music`.
* `"format": "{icon} {text}"`: This defines how the information will be displayed in Waybar. `{icon}` will be replaced by one of the icons in `format-icons`, and `{text}` will be the music information.
* `"format-icons"`: This section defines the icons to be used based on the music player's status.
