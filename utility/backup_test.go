package utility

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCommand is a mock for exec.Command
type MockCommand struct {
	mock.Mock
}

func (m *MockCommand) Run() error {
	args := m.Called()
	return args.Error(0)
}

func TestCreateDirs(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		isFile  bool
		wantErr bool
	}{
		{
			name:    "create directory",
			dir:     "testdir",
			isFile:  false,
			wantErr: false,
		},
		{
			name:    "create parent directory for file",
			dir:     "testdir/file.txt",
			isFile:  true,
			wantErr: false,
		},
		{
			name:    "empty directory",
			dir:     "",
			isFile:  false,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			fullPath := filepath.Join(tmpDir, tt.dir)

			err := createDirs(fullPath, tt.isFile)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.isFile {
					assert.DirExists(t, filepath.Dir(fullPath))
				} else if tt.dir != "" {
					assert.DirExists(t, fullPath)
				}
			}
		})
	}
}

func TestBackupTo(t *testing.T) {
	tests := []struct {
		name       string
		sourceDir  string
		destDir    string
		exclude    string
		setup      func()
		mockCmd    func() *exec.Cmd
		wantErr    bool
		errMessage string
	}{
		{
			name:      "successful backup",
			sourceDir: "source",
			destDir:   "dest",
			exclude:   "exclude",
			setup:     func() {},
			mockCmd: func() *exec.Cmd {
				cmd := exec.Command("echo", "rsync mock")
				return cmd
			},
			wantErr: false,
		},
		{
			name:       "empty source or dest",
			sourceDir:  "",
			destDir:    "",
			exclude:    "",
			setup:      func() {},
			mockCmd:    nil,
			wantErr:    false, // Returns nil for empty inputs
			errMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test environment
			tmpDir := t.TempDir()
			sourcePath := filepath.Join(tmpDir, tt.sourceDir)
			destPath := filepath.Join(tmpDir, tt.destDir)

			// Create source directory if it doesn't exist
			if tt.sourceDir != "" {
				err := os.MkdirAll(sourcePath, 0755)
				assert.NoError(t, err)
			}

			// Run the test
			err := BackupTo(sourcePath, destPath, tt.exclude)

			// Assertions
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMessage != "" {
					assert.Contains(t, err.Error(), tt.errMessage)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBackupToWithCreationDir(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(string) error
		wantErr bool
	}{
		{
			name: "successful backup with timestamp dir",
			setup: func(tmpDir string) error {
				sourceDir := filepath.Join(tmpDir, "source")
				return os.MkdirAll(sourceDir, 0755)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Setup test environment
			err := tt.setup(tmpDir)
			assert.NoError(t, err)

			// Run the test
			sourcePath := filepath.Join(tmpDir, "source")
			destPath := filepath.Join(tmpDir, "dest")

			err = BackupToWithCreationDir(sourcePath, destPath, "exclude")

			// Assertions
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Verify backup directory was created
				matches, err := filepath.Glob(filepath.Join(sourcePath, BACKUP_AT_DIR+"_*"))
				assert.NoError(t, err)
				assert.NotEmpty(t, matches)
			}
		})
	}
}

func TestGitBackupTo(t *testing.T) {
	tests := []struct {
		name       string
		sourceDir  string
		destDir    string
		setup      func()
		mockCmd    func() *exec.Cmd
		wantErr    bool
		errMessage string
	}{
		{
			name:      "successful git clone",
			sourceDir: "source",
			destDir:   "dest",
			setup:     func() {},
			mockCmd: func() *exec.Cmd {
				return exec.Command("echo", "git clone mock")
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourcePath := filepath.Join(tmpDir, tt.sourceDir)
			destPath := filepath.Join(tmpDir, tt.destDir)

			// Create source directory if it doesn't exist
			if tt.sourceDir != "" {
				err := os.MkdirAll(sourcePath, 0755)
				assert.NoError(t, err)
			}

			// Mock the function
			oldExecCMD := execCMD
			defer func() { execCMD = oldExecCMD }()
			execCMD = func(cmd *exec.Cmd) error {
				log.Printf("echo git clone mock")
				exec.Command("echo", "git clone mock")
				return nil
			}

			// Run the test
			err := GitBackupTo(sourcePath, destPath)

			// Assertions
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMessage != "" {
					assert.Contains(t, err.Error(), tt.errMessage)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBackupToWithExcludeFile(t *testing.T) {
	tests := []struct {
		name        string
		sourceDir   string
		destDir     string
		excludeFile string
		setup       func(string) error
		wantErr     bool
		errMessage  string
	}{
		{
			name:        "successful backup with exclude file",
			sourceDir:   "source",
			destDir:     "dest",
			excludeFile: "exclude.txt",
			setup: func(tmpDir string) error {
				sourcePath := filepath.Join(tmpDir, "source")
				err := os.MkdirAll(sourcePath, 0755)
				if err != nil {
					return err
				}
				// Create exclude file
				excludePath := filepath.Join(tmpDir, "exclude.txt")
				return os.WriteFile(excludePath, []byte("*.tmp\n*.log"), 0644)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Setup test environment
			err := tt.setup(tmpDir)
			assert.NoError(t, err)

			// Run the test
			sourcePath := filepath.Join(tmpDir, tt.sourceDir)
			destPath := filepath.Join(tmpDir, tt.destDir)
			excludePath := filepath.Join(tmpDir, tt.excludeFile)

			err = BackupToWithExcludeFile(sourcePath, destPath, excludePath)

			// Assertions
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMessage != "" {
					assert.Contains(t, err.Error(), tt.errMessage)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestExecCMD(t *testing.T) {
	tests := []struct {
		name    string
		cmd     *exec.Cmd
		wantErr bool
	}{
		{
			name:    "successful command",
			cmd:     exec.Command("echo", "test"),
			wantErr: false,
		},
		{
			name:    "failed command",
			cmd:     exec.Command("nonexistentcommand"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := execCMD(tt.cmd)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBackupToOriginal(t *testing.T) {
	currDir := t.TempDir()
	baseSourceDir := filepath.Join(currDir, "testdatasrc")
	baseDestDir := filepath.Join(baseSourceDir, "testdatadst")
	err := createDirs(baseSourceDir, false)
	if err != nil {
		return
	}
	tests := []struct {
		sourceDir   string
		destDir     string
		excludePath string
	}{
		{
			sourceDir:   baseSourceDir,
			destDir:     baseDestDir,
			excludePath: "",
		},
	}

	for _, tt := range tests {
		if err := BackupTo(tt.sourceDir, tt.destDir, tt.excludePath); err != nil {
			t.Error(err)
		}
		// TODO - check that the folder are correctly created
		// TODO - delete them at the end
	}
}
