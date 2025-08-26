package backup

// copyOptions destination directory options
type copyOptions struct {
	// source of the main folder
	source string
	// exclude a folder starting from the main one
	exclude string
	// skip the file if it's true
	skip bool
	// customDest, the custom destination where need to be stored
	customDest string
}

type backupper interface {
	Backup() error
}
