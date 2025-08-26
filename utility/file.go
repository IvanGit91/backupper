package utility

import (
	"os"
	"path/filepath"
)

var BaseRootFolder = string(os.PathSeparator) + filepath.Join("home", "ivan")
var BaseBackupFolder = string(os.PathSeparator) + filepath.Join("home", "ivan", "MyBackups")

func IsDirectory(path string) (bool, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return fileInfo.IsDir(), nil
}

func IsFile(path string) (bool, error) {
	directory, err := IsDirectory(path)
	if err != nil {
		return false, err
	}
	return !directory, nil
}

func IsFileStat(path string) (bool, error) {
	isFile := false
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	switch mode := fi.Mode(); {
	case mode.IsRegular():
		isFile = true
	}
	return isFile, nil
}

func IsDirStat(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return fi.IsDir(), nil
}

// FileExists reports whether the named file exists as a boolean
func FileExists(name string) bool {
	if fi, err := os.Stat(name); err == nil {
		if fi.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// DirExists reports whether the dir exists as a boolean
func DirExists(name string) bool {
	if fi, err := os.Stat(name); err == nil {
		if fi.Mode().IsDir() {
			return true
		}
	}
	return false
}

// PathExists return whether the path exists or not
func PathExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return false
	}
	return true
}
