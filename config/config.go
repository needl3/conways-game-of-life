package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/needl3/conways-game-of-life/world/cell"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v1"
)

const DELIMETER = "\r\n"

type Config struct {
	GameData GameData `yaml:"GameData"`
	Settings Settings `yaml:"Settings"`
}

type GameData struct {
	Rows     uint   `yaml:"Rows"`
	Cols     uint   `yaml:"Cols"`
	SeedData string `yaml:"SeedData"`
}
type Settings struct {
	Fps uint `yaml:"Fps"`
}

const DEFAULT_CONFIG_FILE_NAME = "gol.yaml"

func LoadConfig() (*Config, error) {
	configFileName := os.Getenv("CONFIG")
	if configFileName == "" {
		log.Info().Msgf("Loading default config: %s", DEFAULT_CONFIG_FILE_NAME)
		configFileName = DEFAULT_CONFIG_FILE_NAME
	}

	cfg := Config{}
	f, err := os.ReadFile(configFileName)
	if err != nil {
		return nil, errors.New("No config data found to initialize the world.")
	}

	err = yaml.Unmarshal(f, &cfg)
	if err != nil {
		return nil, errors.New("Invalid config data detected.")
	}
	log.Info().Msgf("Loaded config successfully")

	return &cfg, nil
}

func (cfg *Config) LoadAliveCells() []cell.Cell {
	liveCells := []cell.Cell{}
	for _, cellData := range strings.Split(cfg.GameData.SeedData, DELIMETER) {
		cellPosition := strings.Split(cellData, ",")
		cellPositionRow, err := strconv.Atoi(cellPosition[0])
		if err != nil {
			errMsg := "Invalid cell position detected on seed data"
			log.Error().Err(err).Msg(errMsg)
			panic(errMsg)
		}
		cellPositionCol, err := strconv.Atoi(cellPosition[1])
		if err != nil {
			errMsg := "Invalid cell position detected on seed data"
			log.Error().Err(err).Msg(errMsg)
			panic(errMsg)
		}
		liveCells = append(liveCells, cell.NewAliveCell(uint(cellPositionRow), uint(cellPositionCol)))
	}
	return liveCells
}
