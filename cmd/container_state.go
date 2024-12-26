package cmd

import (
	"encoding/json"
	"github.com/LarsNieuwenhuizen/container-runtime/helpers"
	"os"
)

const containerStateFilePath = "/tmp/container_state.json"

type ContainerBase struct {
	Hostname               string
	CleanupAfterCompletion bool
	ChrootDirectory        string
}

var container ContainerBase

func initContainer() {
	name, _ := helpers.GetRandomString(5)
	container = ContainerBase{
		Hostname:               name,
		CleanupAfterCompletion: true,
		ChrootDirectory:        "/home/lars/containers/" + name,
	}
}

func loadContainerState(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(&container)
}

func saveContainerState(filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(container)
}
