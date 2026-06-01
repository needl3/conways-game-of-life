package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/needl3/conways-game-of-life/config"
	"github.com/needl3/conways-game-of-life/world"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	DEFAULT_ROWS = 5
	DEFAULT_COLS = 5
)

var (
	rows    = flag.Uint("rows", 0, fmt.Sprintf("Number of rows on world. Default %d", DEFAULT_ROWS))
	cols    = flag.Uint("cols", 0, fmt.Sprintf("Number of cols on world. Default %d", DEFAULT_COLS))
	help    = flag.Bool("help", false, "Shows how to use run the tool")
	guiMode = flag.Bool("gui", false, "Launch web-based GUI (open localhost:8080 in browser)")
)

func init() {
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
}

func main() {
	flag.Parse()

	if *help {
		fmt.Println("USAGE")
		fmt.Println("Default Mode: go run .")
		fmt.Println("Custom config: CONFIG=<path_to_config> go run .")
		fmt.Println("Override config rows and cols: go run . -rows <row> -cols <col>")
		return
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Error().Err(err).Msg("Could not load config data")
		os.Exit(1)
	}

	for *rows == 0 || *cols == 0 {
		log.Info().Msgf("No rows/cols supplied. Using from config: (%d, %d)", cfg.GameData.Rows, cfg.GameData.Cols)
		*rows = cfg.GameData.Rows
		*cols = cfg.GameData.Cols
	}

	if *guiMode {
		runGUI(cfg, *rows, *cols)
		return
	}

	m := world.NewWorld(*rows, *cols)
	m.Seed(cfg.LoadAliveCells())
	go m.Display()
	waitInterval := 1000 / cfg.Settings.Fps
	for m.Next() {
		time.Sleep(time.Duration(waitInterval) * time.Millisecond)
	}
}
