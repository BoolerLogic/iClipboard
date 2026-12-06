package openfolder

import "os/exec"

// start returns after launching the file manager and reaps the helper process
// when it exits, without delaying the HTTP response while the window is open.
func start(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
