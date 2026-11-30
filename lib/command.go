package lib

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

var CommandContext, CancelCommands = context.WithCancel(context.Background())

var (
	commandMu sync.Mutex
	commands  sync.WaitGroup
)

func trackCommand() (func(), error) {
	commandMu.Lock()
	defer commandMu.Unlock()
	if err := CommandContext.Err(); err != nil {
		return nil, err
	}
	commands.Add(1)
	return commands.Done, nil
}

func StopCommandsAndWait() {
	CancelCommands()
	commandMu.Lock()
	commandMu.Unlock()
	commands.Wait()
}

func runCommand(name string, args ...string) (string, error) {
	done, err := trackCommand()
	if err != nil {
		return "", err
	}
	defer done()
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined
	err = waitCommand(CommandContext, cmd)
	output := combined.String()
	if ctxErr := CommandContext.Err(); ctxErr != nil {
		return output, ctxErr
	}
	if err != nil {
		err = fmt.Errorf("%w: %s", err, output)
	}
	return output, err
}

func waitCommand(ctx context.Context, cmd *exec.Cmd) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	select {
	case err := <-finished:
		return err
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
		return <-finished
	}
}
