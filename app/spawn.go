package app

import "os/exec"

// startDetached starts cmd and reaps it in the background. A child that is
// started and never waited on stays in the process table as a zombie until
// the parent exits (#531); waiting inline is not an option either, because
// some xdg-open builds block until the opened application closes. Callers
// keep their fire-and-forget semantics.
func startDetached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
