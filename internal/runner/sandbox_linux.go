package runner

import (
	"os"
	"os/exec"
	"syscall"
)

const nobody = 65534

// sandbox drops to the nobody user (when we are root) and puts the child in its own
// process group so a timeout kills everything it spawned. Resource limits come from prlimit.
func sandbox(cmd *exec.Cmd, compiling bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if os.Getuid() == 0 {
		cmd.SysProcAttr.Credential = &syscall.Credential{Uid: nobody, Gid: nobody}
	}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	if p, err := exec.LookPath("prlimit"); err == nil {
		cpu := "--cpu=10"
		if compiling {
			cpu = "--cpu=60"
		}
		args := append([]string{cpu, "--nproc=256", "--fsize=67108864", "--"}, cmd.Args...)
		cmd.Path = p
		cmd.Args = append([]string{p}, args...)
	}
}
