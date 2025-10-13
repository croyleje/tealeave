/*
Copyright © 2025 Jason Croyle

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var termWidth, termHight int

type model struct {
	keys     keyMap
	position int
	help     help.Model
	commands []string
	selected map[int]struct{}
	config   Config
}

type Config struct {
	Commands []struct {
		Label   string `mapstructure:"label"`
		Command string `mapstructure:"command"`
		Args    string `mapstructure:"args"`
	} `mapstructure:"commands"`
	Primary   string `mapstructure:"primary"`
	Secondary string `mapstructure:"secondary"`
	Header    string `mapstructure:"header"`
	Footer    string `mapstructure:"footer"`
}

type keyMap struct {
	Next     key.Binding
	Previous key.Binding
	Quit     key.Binding
	Select   key.Binding
	Help     key.Binding
}

var keys = keyMap{
	Next: key.NewBinding(
		key.WithKeys("tab", "down", "right", "j", "l"),
		key.WithHelp("tab/j/l", "next"),
	),
	Previous: key.NewBinding(
		key.WithKeys("shift+tab", "up", "left", "h", "k"),
		key.WithHelp("shift+tab/h/k", "previous"),
	),
	Quit: key.NewBinding(
		key.WithKeys("esc", "q", "ctrl+c"),
		key.WithHelp("esc/q/ctrl+c", "quit"),
	),
	Select: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "tealeave",
	Short: "A TUI based logout prompt written in Go using the bubbletea framework.",
	Long:  ``,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		defaultCmd()
	},
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Help, k.Quit, k.Select},
		{k.Next, k.Previous},
	}
}

func defaultCmd() {
	// Set default colors for ui elements.
	viper.SetDefault("primary", "4")
	viper.SetDefault("secondary", "13")
	viper.SetDefault("header", "7")
	viper.SetDefault("footer", "8")

	var config Config
	err := viper.Unmarshal(&config)
	cobra.CheckErr(err)
	// if err := viper.Unmarshal(&config); err != nil {
	// 	log.Fatal("Unable to decode into struct:, %v", err)
	// 	return
	// }

	p := tea.NewProgram(initialModel(config))
	if _, err := p.Run(); err != nil {
		cobra.CheckErr(err)
	}

}

func parse(m model, cmd string) {
	for i := 0; i < len(m.config.Commands); i++ {
		switch cmd {
		default:
			if cmd == m.config.Commands[i].Label {
				cmd := exec.Command("sh", "-c", m.config.Commands[i].Command+" "+m.config.Commands[i].Args)
				err := cmd.Run()
				cobra.CheckErr(err)
			}
		}
	}
}

func initialModel(config Config) model {
	var cmds []string
	for i := 0; i < len(config.Commands); i++ {
		cmds = append(cmds, config.Commands[i].Label)
	}

	return model{
		keys:     keys,
		help:     help.New(),
		position: 0,
		commands: cmds,
		selected: make(map[int]struct{}),
		config:   config,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(nil, tea.EnterAltScreen)
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		termWidth, termHight = msg.Width, msg.Height
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, m.keys.Next):
			if m.position < len(m.commands)-1 {
				m.position++
			} else {
				m.position = 0
			}
		case key.Matches(msg, m.keys.Previous):
			if m.position > 0 {
				m.position--
			} else {
				m.position = len(m.commands) - 1
			}
		case key.Matches(msg, m.keys.Select):
			parse(m, m.commands[m.position])
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() string {

	var notSelected = lipgloss.NewStyle().
		Bold(false).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.config.Primary)).
		Foreground(lipgloss.Color(m.config.Primary)).
		Align(lipgloss.Center).
		Width(14).
		Padding(1).
		Margin(1)

	var selected = lipgloss.NewStyle().
		Bold(true).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.config.Secondary)).
		Foreground(lipgloss.Color(m.config.Secondary)).
		Align(lipgloss.Center).
		Width(14).
		Padding(1).
		Margin(1)

	var header = lipgloss.NewStyle().
		Bold(true).
		Italic(true).
		Foreground(lipgloss.Color(m.config.Header)).
		Margin(0, 0, 1, 0)

	var footer = lipgloss.NewStyle().
		Italic(true).
		Faint(true).
		Foreground(lipgloss.Color(m.config.Footer))

	appName := header.Render("teaLeave v0.1")
	var doc string

	for i, cmd := range m.commands {
		var render string
		if m.position == i {
			render = selected.Render(fmt.Sprintf("%s", cmd))
		} else {
			render = notSelected.Render(fmt.Sprintf("%s", cmd))
		}

		doc = lipgloss.JoinHorizontal(lipgloss.Center, doc, render)
	}

	doc = lipgloss.JoinVertical(lipgloss.Center, appName, doc)

	doc = lipgloss.JoinVertical(lipgloss.Center, doc, footer.Render("\nVim keys or Tab/Shift-Tab to select [Enter] to execute."))

	doc = lipgloss.JoinVertical(lipgloss.Center, doc, footer.Render("Press esc/q to quit."))

	textWidth, textHeight := lipgloss.Size(doc)
	marginW, marginH := (termWidth-textWidth)/2, (termHight-textHeight)/2

	return lipgloss.NewStyle().Margin(marginH, marginW).Render(doc)
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.config/tealeave/config.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("flag", "f", false, "flag description")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".tealeave" (without extension).
		viper.AddConfigPath(".")
		viper.AddConfigPath(home + "/.config/tealeave/")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	// if err := viper.ReadInConfig(); err == nil {
	// 	fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	// }

	// TODO: Add parsing of individual errors and generate default config.
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if desired
			cobra.CheckErr(err)
		} else {
			// Config file was found but another error was produced
			cobra.CheckErr(err)
		}
	}

	// Config file found and successfully parsed

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
