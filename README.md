# Pls Rember Daily

![image](https://i.redd.it/gxanhyonnlza1.png)

pls rember that wen u feel scare or frigten never forget ttimes wen u feeled happy

wen day is dark alway rember happy day

## Building

Requires Go 1.26.2 or newer with `cgo` enabled

Output is inside the `dist\` folder

### Windows

Requires MinGW-w64 (`gcc` and `g++`) on your `PATH`

```powershell
.\build.ps1 -Version v1.2.3
```

`-Version` is required and uses the `vMAJOR.MINOR.PATCH` format

Optional flags:

- `-AllowMultipleRuns` plays the video every time instead of once per day
- `-SkipStartupDelay` skips the short delay before playing

### Linux

Requires `pkg-config` and the development files for GTK 4.8 or newer and X11

```bash
./build-linux.sh -Version v1.2.3
```

## Installing

Run the executable and pls rember

- **Windows:** copies itself to `%APPDATA%\PlsRemberDaily\` and offers updates from GitHub after the video has finished playing
- **Linux:** starts from wherever the binary is, move it somewhere permanent first e.g `~/.local/bin`, it offers to update itself after the video

## Releasing

```powershell
.\build.ps1 -Version v1.2.3
```

Upload `dist\PlsRemberDaily.exe` and `dist/PlsRemberDaily` to a GitHub release tagged `v1.2.3`, the tag must match `-Version`

## Uninstalling

Run the executable with `-uninstall`

- **Windows:**

  ```powershell
  .\PlsRemberDaily.exe -uninstall
  ```

Running from any location should automatically delete the exe in `%APPDATA%\PlsRemberDaily\` and startup entries

- **Linux:**

The binary itself is not removed, so delete it manually afterwards

  ```bash
  ./PlsRemberDaily -uninstall
  ```

## Adding videos

1. Put the file in `assets/videos/`, then embed it and add an accessor in `assets/assets.go` (copy `SemberVideo`)
2. **Specific day:** add a line to `scheduledVideos` in `internal/schedule/schedule.go`, e.g. `{matches: onDate(time.December, 25), video: assets.MyVideo},`. For any other rule, write a `func(time.Time) bool` like `isFridayThe13th` and use it as `matches`
3. **Random chance on normal days:** edit `selectFallbackVideo()` in the same file, e.g. `rand.IntN(100) == 0` is 1%

Special thanks to the (now deleted) Youtube channel pls rember daily
