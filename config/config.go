package config

import (
	"log"
	"os"

	"backupper/utility"
)

type Config struct {
	MainSourceDir     string
	BackupRootDir     string
	BackupDestDir     string
	Timestamp         string
	ExcludeListFolder string
}

func (c Config) New() Config {
	if exists := utility.PathExists(c.BackupDestDir); !exists {
		if err := os.MkdirAll(c.BackupDestDir, os.ModePerm); err != nil {
			log.Fatalf("Failed to create backup directory: %v", err)
		}
	}
	return c
}
