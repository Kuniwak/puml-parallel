// Package pyglue runs csdfbmc.nl_glue, the Python natural-language glue the
// Go glues answer as.
package pyglue

import "os/exec"

// PythonGlueCommand is csdfbmc.nl_glue of language, run by python3 in root,
// the root of the repository.
func PythonGlueCommand(root, language string) *exec.Cmd {
	cmd := exec.Command("python3", "-E", "-s", "-B", "-m", "csdfbmc.nl_glue", language)
	cmd.Dir = root
	return cmd
}
