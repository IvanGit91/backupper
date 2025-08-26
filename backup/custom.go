package backup

import (
	"backupper/config"
	"backupper/utility"
)

type Custom struct {
	b         base
	Backupper config.JSONBackupper
}

var _ backupper = Custom{}

func (p Custom) Backup() error {
	// Copy file with the exclusion list
	for _, path := range p.Backupper.WithExclusionPaths {
		if err := utility.BackupToWithExcludeFile(path.Source, path.Dest, path.ExclusionFilename); err != nil {
			return err
		}
	}

	// Copy git projects
	for _, path := range p.Backupper.WithGitPaths {
		if err := utility.GitBackupTo(path.Source, path.Dest); err != nil {
			return err
		}
	}

	// Copy absolute path
	for _, path := range p.Backupper.WithAbsolutePaths {
		if err := utility.BackupTo(path.Source, path.Dest, path.ExcludePath); err != nil {
			return err
		}
	}
	return nil
}
