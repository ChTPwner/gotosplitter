# GotoSplitter

GotoSplitter connects an SNI/QUsb2Snes server to LiveSplit One and evaluates game definition files to trigger timer actions.

## Game definition settings

The settings file is stored at `$HOME/.config/gotosplitter/config.json`. Game definitions are configured with:

- `game_definition_folder`: the folder containing JSON definition files. By default, this is the same directory as `config.json`.
- `current_game_definition`: the selected JSON filename within that folder, not a full path.
- `event_file`: optional setting for the ordered-definition tracking path; it does not provide game or category metadata through LiveSplit One.

For example:

```json
{
  "game_definition_folder": "/home/player/.config/gotosplitter",
  "current_game_definition": "super_metroid.json"
}
```

If `current_game_definition` is empty, GotoSplitter selects the first `.json` file alphabetically in the configured folder. The search is not recursive. Startup requires a viable definition: if the folder contains no JSON definitions, the selected file is missing, or the definition cannot be parsed, GotoSplitter displays the startup error in the UI, prints it in the terminal, and exits with a failure status. Correct the folder or filename in `config.json` and relaunch to recover.

Use the **Browse** or **Use folder** controls to change the folder, then choose a filename from **Current game definition**. Changes are saved to `config.json` and the selected definition is applied immediately; changing the definition resets the current run tracking. Existing configurations using the old `game_definition` file path are migrated to the folder and filename settings when loaded.

LiveSplit One does not expose game or category metadata through its WebSocket protocol, so choose the game definition in GotoSplitter. When no ordered event file is selected, GotoSplitter queries the timer state and current segment name using the supported `getCurrentState` and `getSegmentName` commands. The **Reset timer** control asks whether to save the attempt, discard it, or cancel; cancel sends no reset.

## Run lifecycle

- **Before a run:** GotoSplitter waits for a LiveSplit One client and connects to SNI. It checks the active definition at 50 ms intervals. If the definition has an `autostart` condition, it starts the timer when that condition matches (including any sequential `next` conditions). Without `autostart`, start the timer manually.
- **During a run:** GotoSplitter evaluates the current split's memory condition and sends a split action when it matches, then moves on to the next definition. With an ordered event file configured, it follows definition order; otherwise it reads LiveSplit One's current segment name and matches it to a definition. If a segment has no matching definition, it sends LiveSplit's skip action.
- **After a run:** When LiveSplit One reports that the timer is no longer running, GotoSplitter clears its split and condition-sequence progress so tracking can start fresh on the next attempt. Use **Reset timer** to reset explicitly; choose whether to save or discard the attempt, or cancel to leave it unchanged.

## Installing

Download the package for your platform from the [latest release](https://github.com/ChTPwner/gotosplitter/releases/latest):

| Platform | File | How to install |
| :--- | :--- | :--- |
| Windows (x64) | `GotoSplitter-<version>-windows-amd64.exe` | No installer needed: save the file and double-click it. The executable is not code-signed, so if SmartScreen warns you, choose **More info → Run anyway**. |
| macOS (Apple Silicon & Intel) | `GotoSplitter-<version>-macos-universal.pkg` | Open the package to install `GotoSplitter.app` into `/Applications`. The app is ad-hoc signed only: the first time you launch it, right-click it in Finder and choose **Open** (or allow it under **System Settings → Privacy & Security**). |
| Linux (x64) | `GotoSplitter-<version>-linux-amd64.tar.gz` | Extract it with `tar -xzf GotoSplitter-<version>-linux-amd64.tar.gz` and run `./GotoSplitter`. You need an X11 or Wayland desktop with OpenGL (on Debian/Ubuntu: `sudo apt install libgl1 libxkbcommon0`). |

Packaged builds open their window without a terminal. Settings are stored in `$HOME/.config/gotosplitter/config.json` (`%USERPROFILE%\.config\gotosplitter\config.json` on Windows), and that same folder holds the log files from the five most recent sessions (`gotosplitter_<timestamp>.log`).

## Running

Start GotoSplitter (the installed app, or `go run .` from a source checkout) to open its settings window. The application starts its LiveSplit One WebSocket server at `ws://localhost:16834` and connects to SNI at `ws://127.0.0.1:23074` by default.

To connect LiveSplit One via its websocker client, go to "Settings", click on "Connect" in the "Network/Server Connection" section and type: `ws://127.0.0.1:16834`. Then click OK.
It has to be done everytime Gotosplitter is started or restarted, since the client does not connect automatically.

To build from source, you need Go and the [Fyne prerequisites](https://docs.fyne.io/started/) (a C compiler, plus the OpenGL, X11 and Wayland development headers on Linux).

Set `GOTOSPLITTER_DEBUG=1` to print evaluator memory-monitoring diagnostics in the terminal. Each normalized memory address is logged once per process. To see this output with the macOS package, launch the app from a terminal: `GOTOSPLITTER_DEBUG=1 /Applications/GotoSplitter.app/Contents/MacOS/goto_splitter`.

If SNI disconnects, GotoSplitter reconnects on a subsequent poll. For Super Metroid autostart, connect LiveSplit One before starting a new game: the definition first waits for WRAM `0x0998 == 0x02`, then for `0x0DE2 == 0x0C`. The debug output shows the first observed value for each step; the SNI request uses the corresponding QUsb2Snes WRAM address (for example, `0xF50998`).

## Releasing

The [Build & Release workflow](.github/workflows/release.yml) runs `go vet` and the tests, then builds all three platforms on every push to `main` and on every pull request, and uploads the results as workflow artifacts. Pushing a `v*` tag (for example `git tag v1.1.0 && git push origin v1.1.0`) also stamps that version into `FyneApp.toml` and publishes a GitHub Release with the binaries attached. Tags with a suffix such as `v1.1.0-rc1` are published as pre-releases.

The app icon is `Icon.png`, rendered from `Icon.svg` and referenced from `FyneApp.toml`.
