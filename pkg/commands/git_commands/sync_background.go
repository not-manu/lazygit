package git_commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-errors/errors"
	"github.com/samber/lo"
)

const backgroundPushPollInterval = 250 * time.Millisecond

type BackgroundPushError struct {
	FailedPush int
	Output     string
}

func (self *BackgroundPushError) Error() string {
	return self.Output
}

func (self *SyncCommands) backgroundPushDir() string {
	return filepath.Join(self.repoPaths.RepoGitDirPath(), "lazygit-push")
}

func (self *SyncCommands) backgroundPushFile(name string) string {
	return filepath.Join(self.backgroundPushDir(), name)
}

func (self *SyncCommands) backgroundPushRunning() bool {
	if _, err := os.Stat(self.backgroundPushFile("exit")); err == nil {
		return false
	}

	content, err := os.ReadFile(self.backgroundPushFile("pid"))
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	return err == nil && processAlive(pid)
}

func (self *SyncCommands) RunningBackgroundPushBranches() []string {
	if !self.backgroundPushRunning() {
		return nil
	}

	content, err := os.ReadFile(self.backgroundPushFile("branches"))
	if err != nil {
		return nil
	}

	return strings.Fields(string(content))
}

func (self *SyncCommands) PushInBackground(branchNames []string, pushes []PushOpts) error {
	if self.backgroundPushRunning() {
		return errors.New(self.Tr.BackgroundPushAlreadyRunning)
	}

	script, err := self.backgroundPushScript(pushes)
	if err != nil {
		return err
	}

	dir := self.backgroundPushDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range []string{"exit", "reported", "pid"} {
		if err := os.Remove(self.backgroundPushFile(name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.WriteFile(self.backgroundPushFile("branches"), []byte(strings.Join(branchNames, "\n")+"\n"), 0o644); err != nil {
		return err
	}

	log, err := os.Create(self.backgroundPushFile("log"))
	if err != nil {
		return err
	}
	defer log.Close()

	cmd := self.cmd.New([]string{"sh", "-c", script, "sh", dir}).
		AddEnvVars("GIT_TERMINAL_PROMPT=0", "LANG=C", "LC_ALL=C", "LC_MESSAGES=C").
		GetCmd()
	cmd.Stdout = log
	cmd.Stderr = log
	detachProcess(cmd)

	self.Log.WithField("command", strings.Join(cmd.Args, " ")).Info("RunCommand")
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()

	if err := os.WriteFile(self.backgroundPushFile("pid"), []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644); err != nil {
		return err
	}

	return self.WaitForBackgroundPush()
}

func (self *SyncCommands) backgroundPushScript(pushes []PushOpts) (string, error) {
	lines := make([]string, 0, len(pushes))
	for i, opts := range pushes {
		argv, err := self.pushArgv(opts)
		if err != nil {
			return "", err
		}
		quoted := lo.Map(argv, func(arg string, _ int) string { return shellQuote(arg) })
		lines = append(lines, fmt.Sprintf("%s || exit %d", strings.Join(quoted, " "), i+1))
	}

	return fmt.Sprintf("(\n%s\n)\necho $? > \"$1/exit.tmp\" && mv \"$1/exit.tmp\" \"$1/exit\"\n", strings.Join(lines, "\n")), nil
}

func shellQuote(arg string) string {
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

func (self *SyncCommands) WaitForBackgroundPush() error {
	for self.backgroundPushRunning() {
		time.Sleep(backgroundPushPollInterval)
	}

	return self.TakeBackgroundPushResult()
}

func (self *SyncCommands) TakeBackgroundPushResult() error {
	content, err := os.ReadFile(self.backgroundPushFile("exit"))
	if err != nil {
		return nil
	}

	reported, err := os.OpenFile(self.backgroundPushFile("reported"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	reported.Close()

	failedPush, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil || failedPush == 0 {
		return nil
	}

	output, _ := os.ReadFile(self.backgroundPushFile("log"))
	return &BackgroundPushError{FailedPush: failedPush, Output: strings.TrimSpace(string(output))}
}
