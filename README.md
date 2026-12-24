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

## Running

Run `go run .` to start GotoSplitter and open its settings window. The application starts its LiveSplit One WebSocket server at `ws://localhost:16834` and connects to SNI at `ws://127.0.0.1:23074` by default.

Prebuilt downloads are published on the GitHub Releases page: a Linux binary (`.tar.gz`), a Windows `.exe`, and a universal macOS `.pkg` that installs `GotoSplitter.app` into `/Applications`. The macOS package is ad-hoc signed only, so on first launch right-click the app and choose **Open**.

Set `GOTOSPLITTER_DEBUG=1` to print evaluator memory-monitoring diagnostics in the terminal. Each normalized memory address is logged once per process.

If SNI disconnects, GotoSplitter reconnects on a subsequent poll. For Super Metroid autostart, connect LiveSplit One before starting a new game: the definition first waits for WRAM `0x0998 == 0x02`, then for `0x0DE2 == 0x0C`. The debug output shows the first observed value for each step; the SNI request uses the corresponding QUsb2Snes WRAM address (for example, `0xF50998`).

## Releasing

The [Build & Release workflow](.github/workflows/release.yml) runs `go vet` and the tests, then builds all three platforms on every push to `main` and on every pull request, and uploads the results as workflow artifacts. Pushing a `v*` tag (for example `git tag v1.1.0 && git push origin v1.1.0`) also stamps that version into `FyneApp.toml` and publishes a GitHub Release with the binaries attached. Tags with a suffix such as `v1.1.0-rc1` are published as pre-releases.

The app icon is `Icon.png`, rendered from `Icon.svg` and referenced from `FyneApp.toml`.
