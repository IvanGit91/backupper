# Backupper

A flexible and efficient backup utility written in Go that simplifies file and directory backup operations using JSON configuration files. The tool leverages `rsync` for fast, incremental backups and provides support for different backup strategies including exclusion lists, Git repository cloning, and absolute path backups.

## Features

- **JSON Configuration**: Define backup tasks using simple JSON configuration files
- **Multiple Backup Types**:
  - **Exclusion File Backups**: Backup with exclusion lists (using rsync exclude files)
  - **Git Repository Backups**: Clone Git repositories to backup destinations
  - **Absolute Path Backups**: Backup specific paths with optional single directory exclusion
- **Incremental Backups**: Uses rsync for efficient incremental backup operations
- **Cross-Platform**: Works on Linux, macOS, and Windows (requires rsync)
- **Progress Tracking**: Real-time progress display during backup operations
- **Empty Directory Pruning**: Automatically removes empty directories from backups

## Prerequisites

- Go 1.22 or later
- `rsync` installed on your system
- `git` (required only for Git repository backups)

### Installing rsync

**Ubuntu/Debian:**
```bash
sudo apt update && sudo apt install rsync
```

**macOS:**
```bash
brew install rsync
```

**Windows:**
Install rsync through WSL, Cygwin, or use Windows Subsystem for Linux.

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd backupper
```

2. Build the project:
```bash
go build -o backupper
```

3. (Optional) Install globally:
```bash
go install
```

## Configuration

Create a `backupper.json` file in the same directory as the executable. The configuration file supports three types of backup operations:

### Configuration Structure

```json
{
  "withExclusionPaths": [
    {
      "source": "/path/to/source",
      "dest": "/path/to/destination", 
      "exclusionFilename": "exclude/generic.list"
    }
  ],
  "withGitPaths": [
    {
      "source": "/path/to/git/repo",
      "dest": "/path/to/backup/location"
    }
  ],
  "withAbsolutePaths": [
    {
      "source": "/path/to/source",
      "dest": "/path/to/destination",
      "excludePath": "optional/exclude/directory"
    }
  ]
}
```

### Backup Types

#### 1. Exclusion File Backups (`withExclusionPaths`)

Uses rsync with exclusion files to skip unwanted files and directories.

**Parameters:**
- `source`: Source directory path
- `dest`: Destination directory path
- `exclusionFilename`: Path to exclusion list file (relative to executable)

**Example exclusion file (`exclude/generic.list`):**
```
node_modules
venv
vendor
.vscode
*.tmp
*.log
.DS_Store
```

#### 2. Git Repository Backups (`withGitPaths`)

Clones Git repositories to backup locations.

**Parameters:**
- `source`: Git repository path (local or remote)
- `dest`: Destination directory for the cloned repository

#### 3. Absolute Path Backups (`withAbsolutePaths`)

Direct backup with optional single directory exclusion.

**Parameters:**
- `source`: Source directory path
- `dest`: Destination directory path
- `excludePath`: Single directory to exclude (relative to source, optional)

## Usage

### Basic Usage

1. Create your `backupper.json` configuration file:
```bash
cp backupper_sample.json backupper.json
```

2. Edit the configuration file with your backup paths:
```bash
nano backupper.json
```

3. Run the backup:
```bash
./backupper
```

### Example Configuration

```json
{
  "withExclusionPaths": [
    {
      "source": "/home/user/Documents",
      "dest": "/media/backup/Documents",
      "exclusionFilename": "exclude/generic.list"
    },
    {
      "source": "/home/user/Projects", 
      "dest": "/media/backup/Projects",
      "exclusionFilename": "exclude/development.list"
    }
  ],
  "withGitPaths": [
    {
      "source": "/home/user/my-important-repo",
      "dest": "/media/backup/git-repos/my-important-repo"
    },
    {
      "source": "https://github.com/user/remote-repo.git",
      "dest": "/media/backup/git-repos/remote-repo"
    }
  ],
  "withAbsolutePaths": [
    {
      "source": "/home/user/Photos",
      "dest": "/media/backup/Photos",
      "excludePath": ".thumbnails"
    }
  ]
}
```

### Running Tests

```bash
go test ./...
```

### Development

The project structure:

```
backupper/
├── backup/          # Backup implementation
│   ├── backup.go    # Backup interface
│   ├── base.go      # Base backup functionality  
│   └── custom.go    # Custom JSON-based backup
├── config/          # Configuration handling
│   ├── config.go    # Configuration interface
│   └── jsonconfig.go # JSON configuration implementation
├── exclude/         # Default exclusion files
│   └── generic.list # Common exclusion patterns
├── utility/         # Utility functions
│   ├── backup.go    # Core backup utilities
│   ├── date.go      # Date utilities
│   ├── error.go     # Error handling
│   └── file.go      # File operations
├── main.go          # Application entry point
├── backupper_sample.json # Sample configuration
└── README.md
```

## Command Line Options

Currently, the tool uses a fixed configuration file name (`backupper.json`). The file must be located in the same directory as the executable.

## Error Handling

The tool provides detailed error messages for common issues:

- Missing source directories
- Invalid JSON configuration
- Missing rsync or git commands
- Permission issues
- Invalid paths

## Performance Tips

1. **Use exclusion files** for large directories with many unwanted files (like `node_modules`)
2. **Run incremental backups** regularly - rsync only transfers changed files
3. **Exclude temporary files** and caches to reduce backup size
4. **Use absolute paths** to avoid confusion about relative paths

## Troubleshooting

### Common Issues

**Error: "source directory doesn't exist"**
- Verify the source path in your JSON configuration
- Ensure you have read permissions for the source directory

**Error: "rsync failed"** 
- Ensure rsync is installed and available in PATH
- Check that destination directory is writable
- Verify exclusion file exists and is readable

**Error: "git clone failed"**
- Ensure git is installed and available in PATH  
- Verify repository URL or path is correct
- Check network connectivity for remote repositories

### Debug Mode

For verbose output, you can modify the rsync arguments in the source code to include `-v` flag for verbose mode.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

If you encounter issues or have questions:

1. Check the troubleshooting section above
2. Review the sample configuration file
3. Ensure all prerequisites are installed
4. Open an issue with detailed error messages and your configuration file (with sensitive paths redacted)
