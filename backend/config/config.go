package config

import "os"

type Config struct {
	Addr           string
	OpenAIKey      string
	OpenTripMapKey string
	PlanningModel  string
}

func Load() *Config {
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	planningModel := os.Getenv("PLANNING_MODEL")
	if planningModel == "" {
		planningModel = "gpt-4o-mini"
	}
	return &Config{
		Addr:           addr,
		OpenAIKey:      os.Getenv("OPENAI_API_KEY"),
		OpenTripMapKey: os.Getenv("OPENTRIPMAP_API_KEY"),
		PlanningModel:  planningModel,
	}
}
