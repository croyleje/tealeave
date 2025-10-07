# tealeave v0.1

A lightweight, configurable _TUI_ based logout prompt written in Go using the
[bubbletea](https://github.com/charmbracelet/bubbletea) library.

## Configuration

_tealeave_ is configured via the `config.yaml` file located at
`~/.config/tealeave/` or the `--config` flag can be used to pass a
different location.  See the `config.yaml` file included in this repo as an
example.  Note commands are rendered in the same order they appear in the config
file.

Font and boarder colors have __not__ been added to the congif file yet if you
want to change the default colors take a look at the comments in `cmd/root.go`.

#### Hyprland Configuration

Below is the _windowrule_ and _bind_ I use to call __tealeave__.

##### windowrule
`windowrule = fullscreen,class:^(tealeave)$`

##### bind
`bind = $mainMod, Q, exec, foot --app-id="tealeave" -e /path/to/tealeave`

## Building

After changing the default colors in the `cmd/root.go` file you can use the
`go run main.go` command to test your changes and then use `go build -o tealeave main.go`
command to build the binary.

## Screenshot

![screenshot](./screenshot.png)

### Todo
- [x] Add config file support
- [ ] Add default config generation
- [ ] Add mouse support
- [ ] Add colors to config.yaml
