package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PushInBackgroundRejected = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A detached push that the remote rejects offers to force push",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.PushInBackground = true
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.EmptyCommit("two")

		shell.Clone("some-remote")

		shell.HardReset("HEAD^")

		shell.SetConfig("branch.master.remote", "../some-remote")
		shell.SetConfig("branch.master.pushRemote", "../some-remote")
		shell.SetConfig("branch.master.merge", "refs/heads/master")

		shell.EmptyCommit("three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().Press(keys.Universal.Push)

		t.ExpectPopup().Confirmation().
			Title(Equals("Force push")).
			Content(Equals("Your branch has diverged from the remote branch. Press <esc> to cancel, or <enter> to force push.")).
			Confirm()

		t.FileSystem().FileContent(".git/lazygit-push/exit", Equals("0\n"))

		t.Views().Remotes().Focus().
			Press(keys.Universal.New)

		t.ExpectPopup().Prompt().
			Title(Equals("New remote name:")).Type("some-remote").Confirm()
		t.ExpectPopup().Prompt().
			Title(Equals("New remote url:")).Type("../some-remote").Confirm()
		t.Views().Remotes().Lines(
			Contains("some-remote").IsSelected(),
		).
			PressEnter()

		t.Views().RemoteBranches().IsFocused().Lines(
			Contains("master").IsSelected(),
		).
			PressEnter()

		t.Views().SubCommits().IsFocused().Lines(
			Contains("three"),
			Contains("one"),
		)
	},
})
