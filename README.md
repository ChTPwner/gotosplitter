# GotoSplitter

GotoSplitter connects an SNI/QUsb2Snes server to LiveSplit One and evaluates game definition files to trigger timer actions.

## Requirements

- **GotoSplitter on a desktop:** [Install a release build](#installing) for your platform, or see the source build requirements below. On Linux, you need an X11 or Wayland session and OpenGL support (on Debian/Ubuntu: `sudo apt install libgl1 libxkbcommon0`).
- **A supported SNES device or emulator:** Run your game on a USB-connected SD2SNES/FXPAK Pro with USB2SNES-compatible firmware, or on an emulator supported by your bridge. Follow the bridge's setup instructions so it can detect your device or emulator.
- **An SNI or QUsb2Snes bridge:** Install and start either [SNI](https://github.com/alttpo/sni) or [QUsb2Snes](https://github.com/Skarsnik/QUsb2snes/releases) and leave it running. GotoSplitter expects the bridge's USB2SNES WebSocket endpoint at `ws://127.0.0.1:23074`. If yours uses a different address, set `sni_address` in `config.json` or set `GOTOSPLITTER_SNI_ADDRESS`.
- **A JSON definition for your game:** Before launching, copy a matching file from the [sample definitions](config/definitions/) or [Usb2Snes-Livesplit-Definitions](https://github.com/ChTPwner/Usb2Snes-Livesplit-Definitions) into `$HOME/.config/gotosplitter/` (`%USERPROFILE%\.config\gotosplitter\` on Windows). Create the folder if needed and make sure it's writable. Set `current_game_definition` in `config.json` to the copied filename, as shown in [Game definition settings](#game-definition-settings).
- **LiveSplit One and a splits list:** Open [LiveSplit One](https://one.livesplit.org/) and load or create splits for your run. By default, the segment names must match the names in the definition exactly for GotoSplitter to trigger them. Leave TCP port `16834` free for GotoSplitter, then [connect LiveSplit One after launching](#running).

### Building from source

To use `go run .`, install [Go 1.22 or newer](https://go.dev/dl/) (use a current Go release on macOS) and the [Fyne build prerequisites](https://docs.fyne.io/started/quick/#prerequisites). Build with CGO enabled and the platform's C toolchain:

- **Windows:** A MinGW-w64 compiler on your `PATH`, for example via MSYS2.
- **macOS:** Xcode Command Line Tools (`xcode-select --install`).
- **Linux:** GCC, `pkg-config`, and the OpenGL, X11, Wayland, and xkbcommon development packages. On Debian/Ubuntu: `sudo apt install gcc pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.

## Game definition settings

The settings file is stored at `$HOME/.config/gotosplitter/config.json`. Game definitions are configured with:

- `game_definition_folder`: the folder containing JSON definition files. By default, this is the same directory as `config.json`.
- `current_game_definition`: the selected JSON file's path relative to that folder, not an absolute path.
- `event_file`: optional setting for the ordered-definition tracking path; it does not provide game or category metadata through LiveSplit One.

For example, if you copied `super_metroid.json` to the default folder, create or update `config.json` with:

```json
{
  "current_game_definition": "super_metroid.json"
}
```

If `current_game_definition` is empty or the selected file is missing, GotoSplitter selects the first `.json` file alphabetically in the configured folder and its subfolders. Set the filename explicitly when using the default folder so GotoSplitter doesn't try to load `config.json` as a definition. If no valid definition is loaded, the settings window reports the error and autosplitting won't work until you select a valid definition.

Use the **Browse** or **Use folder** controls to change the folder, then choose a filename from **Current game definition**. Changes are saved to `config.json` and the selected definition is applied immediately; changing the definition resets the current run tracking. Existing configurations using the old `game_definition` file path are migrated to the folder and filename settings when loaded.

LiveSplit One does not expose game or category metadata through its WebSocket protocol, so choose the game definition in GotoSplitter. When no ordered event file is selected, GotoSplitter queries the timer state and current segment name using the supported `getCurrentState` and `getSegmentName` commands. The **Reset timer** control asks whether to save the attempt, discard it, or cancel; cancel sends no reset.

## Run lifecycle

- **Before a run:** GotoSplitter waits for a LiveSplit One client and connects to SNI. It checks the active definition at 15 ms intervals. If the definition has an `autostart` condition, it starts the timer when that condition matches (including any sequential `next` conditions). Without `autostart`, start the timer manually.
- **During a run:** GotoSplitter evaluates the current split's memory condition and sends a split action when it matches, then moves on to the next definition. With an ordered event file configured, it follows definition order; otherwise it reads LiveSplit One's current segment name and matches it to a definition. If a segment has no matching definition, it sends LiveSplit's skip action.
- **After a run:** When LiveSplit One reports that the timer is no longer running, GotoSplitter clears its split and condition-sequence progress so tracking can start fresh on the next attempt. Use **Reset timer** to reset explicitly; choose whether to save or discard the attempt, or cancel to leave it unchanged.

## Installing

Download the package for your platform from the [latest release](https://github.com/ChTPwner/gotosplitter/releases/latest):

| Platform | File | How to install |
| :--- | :--- | :--- |
| Windows (x64) | `GotoSplitter-<version>-windows-amd64.exe` | No installer needed: save the file and double-click it. The executable is not code-signed, so if SmartScreen warns you, choose **More info → Run anyway**. |
| macOS (Apple Silicon & Intel) | `GotoSplitter-<version>-macos-universal.dmg` | Open the disk image, drag `GotoSplitter.app` to the **Applications** shortcut, then eject the disk image. The app is ad-hoc signed only: the first time you launch it, right-click it in Finder and choose **Open** (or allow it under **System Settings → Privacy & Security**). |
| Linux (x64) | `GotoSplitter-<version>-linux-amd64.tar.gz` | Extract it with `tar -xzf GotoSplitter-<version>-linux-amd64.tar.gz` and run `./GotoSplitter`. |

Packaged builds open their window without a terminal. Settings are stored in `$HOME/.config/gotosplitter/config.json` (`%USERPROFILE%\.config\gotosplitter\config.json` on Windows), and that same folder holds the log files from the five most recent sessions (`gotosplitter_<timestamp>.log`).

## Running

Start GotoSplitter (the installed app, or `go run .` from a source checkout) to open its settings window. The application starts its LiveSplit One WebSocket server at `ws://localhost:16834` and connects to SNI at `ws://127.0.0.1:23074` by default.

In LiveSplit One, open **Settings**, click **Connect** in **Network/Server Connection**, enter `ws://127.0.0.1:16834`, and click **OK**. Reconnect each time you restart GotoSplitter.

Set `GOTOSPLITTER_DEBUG=1` to print evaluator memory-monitoring diagnostics in the terminal. Each normalized memory address is logged once per process. To see this output with the installed macOS app, launch it from a terminal: `GOTOSPLITTER_DEBUG=1 /Applications/GotoSplitter.app/Contents/MacOS/goto_splitter`.

If SNI disconnects, GotoSplitter reconnects on a subsequent poll. For Super Metroid autostart, connect LiveSplit One before starting a new game: the definition first waits for WRAM `0x0998 == 0x02`, then for `0x0DE2 == 0x0C`. The debug output shows the first observed value for each step; the SNI request uses the corresponding QUsb2Snes WRAM address (for example, `0xF50998`).

## Releasing

The [Build & Release workflow](.github/workflows/release.yml) runs `go vet` and the tests, then builds all three platforms on every push to `main` and on every pull request, and uploads the results as workflow artifacts. Pushing a `v*` tag (for example `git tag v1.1.0 && git push origin v1.1.0`) also stamps that version into `FyneApp.toml` and publishes a GitHub Release with the binaries attached. Tags with a suffix such as `v1.1.0-rc1` are published as pre-releases.

The app icon is `Icon.png`, rendered from `Icon.svg` and referenced from `FyneApp.toml`.
