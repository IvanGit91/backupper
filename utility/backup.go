package utility

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const BACKUP_AT_DIR = "backup_at"
const TIME_FORMAT = "20060102150405"

func createDirs(dir string, isFile bool) error {
	if isFile {
		dir = filepath.Dir(dir)
	}
	if dir == "." {
		return nil
	}

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		log.Printf("Failed to create backup directory: %v", err)
		return err
	}
	return nil
}

// BackupTo backup a directory with a single OPTIONAL directory to exclude
// the exclude path needs to contain the path relative to the source directory
func BackupTo(sourceDir string, destDir string, excludePath string) error {
	if sourceDir == "" || destDir == "" {
		log.Printf("BackupTo: source or dest is empty")
		return nil
	}
	if exists := PathExists(sourceDir); !exists {
		return errors.New(fmt.Sprintf("source directory doesn't exists: %s", sourceDir))
	}
	if err := createDirs(destDir, false); err != nil {
		return err
	}
	fmt.Printf("Backing up %s to %s with exclude file %s\n", sourceDir, destDir, excludePath)
	// Copy the folder to backup using rsync
	rsyncArgs := []string{
		"-ai",
		"--prune-empty-dirs",
		"--progress",
		"--exclude", excludePath,
		sourceDir,
		destDir,
	}

	cmd := exec.Command("rsync", rsyncArgs...)
	if err := execCMD(cmd); err != nil {
		log.Printf("rsync failed: %v", err)
		return err
	}
	return nil
}

// BackupToWithCreationDir backup a directory with a single OPTIONAL directory to exclude
// the exclude path needs to contain the path relative to the source directory
// it will create also a folder with the timestamp in which the backup was created
func BackupToWithCreationDir(sourceDir string, destDir string, excludePath string) error {
	if err := createDirs(destDir, false); err != nil {
		return err
	}
	backupAtDirWithTs := fmt.Sprintf("%s_%s", BACKUP_AT_DIR, time.Now().Format(TIME_FORMAT))

	fmt.Printf("Backing up %s to %s with exclude file %s\n", sourceDir, destDir, excludePath)
	// Copy the folder to backup using rsync
	rsyncArgs := []string{
		"-ai",
		"--prune-empty-dirs",
		"--progress",
		"--exclude", excludePath,
		"--exclude", BACKUP_AT_DIR + "*",
		sourceDir,
		destDir,
	}

	cmd := exec.Command("rsync", rsyncArgs...)
	if err := execCMD(cmd); err != nil {
		log.Printf("rsync failed: %v", err)
		return err
	}

	// Create the backup at dir with timestamp
	newBackupDir := filepath.Join(sourceDir, backupAtDirWithTs)
	if err := os.Mkdir(newBackupDir, 0755); err != nil {
		log.Printf("Error creating new backup dir: %v", err)
		return err
	}
	return nil
}

// GitBackupTo backup a git project
func GitBackupTo(sourceDir string, destDir string) error {
	if sourceDir == "" || destDir == "" {
		log.Printf("GitBackupTo: source or dest dir is empty")
		return nil
	}
	if exists := PathExists(sourceDir); !exists {
		return errors.New(fmt.Sprintf("source directory doesn't exists: %s", sourceDir))
	}
	if err := createDirs(destDir, false); err != nil {
		return err
	}
	fmt.Printf("Cloning %s to %s\n", sourceDir, destDir)
	cmd := exec.Command("git", "clone", sourceDir, destDir)
	if err := execCMD(cmd); err != nil {
		log.Printf("GitBackupTo: git clone failed: %v", err)
		return err
	}
	return nil
}

// BackupToWithExcludeFile backup a directory with a file list exclusion
// the exclude file needs to contain the path relative to the source directory
// Copy main folder with exclude relative values
func BackupToWithExcludeFile(sourceDir string, destDir string, excludeFile string) error {
	if sourceDir == "" || destDir == "" {
		log.Printf("BackupToWithExcludeFile: source or dest dir is empty")
		return nil
	}
	// check if the given paths exists
	if exists := PathExists(sourceDir); !exists {
		return errors.New(fmt.Sprintf("source directory doesn't exists: %s", sourceDir))
	}
	//if exists := DirExists(destDir); !exists {
	//	return errors.New(fmt.Sprintf("destination directory doesn't exists: %s", destDir))
	//}
	// check if is a file
	isFile, err := IsFileStat(sourceDir)
	if err != nil {
		return err
	}
	// add the separator if it's a folder
	if !isFile && !strings.HasSuffix(sourceDir, string(os.PathSeparator)) {
		sourceDir = sourceDir + string(os.PathSeparator)
	}
	if err := createDirs(destDir, isFile); err != nil {
		return err
	}
	fmt.Printf("Backing up %s to %s with exclude file %s\n", sourceDir, destDir, excludeFile)
	cmd := exec.Command("rsync", "-ai", "--prune-empty-dirs", "--progress", "--exclude-from", excludeFile, sourceDir, destDir)
	if err := execCMD(cmd); err != nil {
		log.Printf("BackupToWithExcludeFile rsync failed: %v", err)
		return err
	}
	return nil
}

// execCMD execute a command and retrieve the error
var execCMD = func(cmd *exec.Cmd) error {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("CMD failed: %v", err)
		return err
	}
	return nil
}
