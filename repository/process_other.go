//go:build !windows

package repository

import "os/exec"

func configureProcess(cmd *exec.Cmd) {
}
