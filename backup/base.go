package backup

type base struct {
}

// ExecFuncs is a convenience method that can be used to execute a sequence
// of simple functions. It is intended to streamline the function calls for
// readability and also to help with the repetitive error handling.
func (*base) ExecFuncs(ff ...func() error) error {
	for _, f := range ff {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}
