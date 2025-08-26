package config

import (
	"encoding/json"
	"io"
	"log"
	"os"
)

type JSONConfig struct {
	JSONPath string
}

type path struct {
	// Source the absolute path of the source target
	Source string `json:"source"`
	// Dest the absolute path of the destination target
	Dest string `json:"dest"`
	// ExcludePath the single path to be excluded
	ExcludePath string `json:"excludePath,omitempty"`
	// ExclusionFilename the list file used by rsync to exclude files
	// it takes relative values based on the Source directory
	ExclusionFilename string `json:"exclusionFilename"`
}

type JSONBackupper struct {
	WithExclusionPaths []path `json:"withExclusionPaths"`
	WithGitPaths       []path `json:"withGitPaths"`
	WithAbsolutePaths  []path `json:"withAbsolute"`
}

func (c JSONConfig) New() JSONBackupper {
	jsonFile, err := os.Open(c.JSONPath)
	if err != nil {
		log.Fatalf("Failed to read json: %v", err)
	}
	defer jsonFile.Close()
	byteValue, _ := io.ReadAll(jsonFile)

	backupper := JSONBackupper{}
	if err := json.Unmarshal(byteValue, &backupper); err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	return backupper
}
