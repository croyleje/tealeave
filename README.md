# tealeave v0.1

A lightweight, configurable _TUI_ based logout prompt written in Go using the
[bubbletea](https://github.com/charmbracelet/bubbletea) library.

## Installation
A pre compiled binary for _tealeave_ is available in this repo or on the release
page of this repo.  Put the binary somewhere in your ___$PATH___ and copy the
default config to the proper location.

## Configuration

_tealeave_ is configured via the `config.yaml` file located at
`~/.config/tealeave/` or the `--config` flag can be used to pass a
different location.  See the `config.yaml` file included in this repo as an
example.  Note commands are rendered in the same order they appear in the config
file.

Colors have been added to the `config.yaml` file but are __not__ required the
values in the example config file are the defaults.

#### Hyprland Configuration

Below is the _windowrule_ and _bind_ I use to call __tealeave__.

##### windowrule
`windowrule = fullscreen,class:^(tealeave)$`

##### bind
`bind = $mainMod, Q, exec, foot --app-id="tealeave" -e /path/to/tealeave`

## Building

To build from source clone this repo then `cd` into the repo and run `go build
-o tealeave main.go`.

## Screenshot

![screenshot](./screenshot.png)

### Todo
- [x] Add config file support
- [ ] Add shutdown hook
- [ ] Add default config generation
- [ ] Add mouse support
- [x] Add colors to config.yaml
