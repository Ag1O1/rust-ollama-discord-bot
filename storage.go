package main

import (
	"encoding/json"
	"os"
)

func saveData() {
	err := os.MkdirAll("data", 0755)
	if err != nil {
		panic(err)
	}

	dataFile, err := os.Create("data/data.json")
	if err != nil {
		panic(err)
	}

	_ = json.NewEncoder(dataFile).Encode(messages)
	_ = dataFile.Close()
}

func loadData() {
	dataFile, err := os.Open("data/data.json")
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		panic(err)
	}

	err = json.NewDecoder(dataFile).Decode(&messages)
	if err != nil {
		panic(err)
	}

	_ = dataFile.Close()

}

func saveConfig() {
	err := os.MkdirAll("data", 0755)
	if err != nil {
		panic(err)
	}

	configFile, err := os.Create("data/config.json")
	if err != nil {
		panic(err)
	}

	_ = json.NewEncoder(configFile).Encode(cfg)
	_ = configFile.Close()
}

func loadConfig() {
	configFile, err := os.Open("data/config.json")
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		panic(err)
	}

	err = json.NewDecoder(configFile).Decode(&cfg)
	if err != nil {
		panic(err)
	}

	_ = configFile.Close()
}
