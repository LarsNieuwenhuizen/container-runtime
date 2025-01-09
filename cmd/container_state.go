package cmd

import (
	"encoding/json"
	"github.com/LarsNieuwenhuizen/container-runtime/helpers"
	"log"
	"os"
	"strings"
)

var containerStateFilePath = ""
var container ContainerBase

type ContainerBase struct {
	Hostname               string
	CleanupAfterCompletion bool
	ChrootDirectory        string
}

func initContainer(saveInformation bool) {
	name, _ := helpers.GetRandomString(5)
	container = ContainerBase{
		Hostname:               name,
		CleanupAfterCompletion: true,
		ChrootDirectory:        "/home/lars/containers/" + name,
	}
	if saveInformation {
		containerStateFilePath = strings.Join(
			[]string{
				"/tmp/container-",
				name,
				".txt",
			},
			"",
		)
		_ = saveContainerState(containerStateFilePath)
	}
	log.Println(containerStateFilePath)
}

func loadContainerState() error {
	if containerStateFilePath == "" {
		log.Fatal("Cannot load state file, no path set")
	}
	file, err := os.Open(containerStateFilePath)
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
