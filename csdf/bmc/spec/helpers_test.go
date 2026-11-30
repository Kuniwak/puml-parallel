package spec

// raised is the Error f panics with, or nil.
func raised(f func()) (err error) {
	defer Catch(&err)
	f()
	return nil
}
