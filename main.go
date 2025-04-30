package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	cell_map "github.com/needl3/conways-game-of-life/cell-map"
	"github.com/needl3/conways-game-of-life/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	DEFAULT_ROWS = 5
	DEFAULT_COLS = 5
)

var (
	rows = flag.Uint("rows", 0, fmt.Sprintf("Number of rows on world. Default %d", DEFAULT_ROWS))
	cols = flag.Uint("cols", 0, fmt.Sprintf("Number of cols on world. Default %d", DEFAULT_COLS))
)

func init() {
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
}

func main() {
	flag.Parse()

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

	m := cell_map.NewMap(*rows, *cols)
	m.Seed(cfg.LoadAliveCells())
	m.PrintMap()
	for m.Next() {
		m.PrintMap()
		time.Sleep(10 * time.Millisecond)
	}
}
