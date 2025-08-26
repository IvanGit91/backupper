package main

import (
	"backupper/backup"
	"backupper/config"
	"log"
	"os"
)

var (
	currDir, _   = os.Getwd()
	jsonFilename = "backupper.json"
)

func main() {
	backupCustom()
}

func backupCustom() {
	jsonConfig := config.JSONConfig{
		JSONPath: currDir + string(os.PathSeparator) + jsonFilename,
	}
	jsonBackupper := backup.Custom{Backupper: jsonConfig.New()}
	if err := jsonBackupper.Backup(); err != nil {
		log.Fatalf("jsonBackupper failed: %v", err)
	}
}
