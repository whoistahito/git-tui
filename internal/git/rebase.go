package git

import (
	"context"
	"fmt"
	"os"
	"strings"
)

type RebaseAction struct {
	Hash    string
	Op      string // pick|reword|squash|fixup|drop|edit
	Subject string
	NewMsg  string // for reword/squash combined messages
}

// BuildTodo renders the rebase todo file (actions in oldest->newest order).
func BuildTodo(actions []RebaseAction) string {
	var b strings.Builder
	for _, a := range actions {
		b.WriteString(fmt.Sprintf("%s %s %s\n", a.Op, a.Hash, a.Subject))
	}
	return b.String()
}

// Message block delimiters for the commit-msg editor helper IPC.
const (
	msgStart = "\x01"
	msgEnd   = "\x02"
)

// InteractiveRebase rebases starting from baseRef (typically "<oldestHash>^").
// The prepared todo and any reworded messages are injected via the self-as-editor
// helper using env vars GITTUI_TODO / GITTUI_MSG.
func (r *Repo) InteractiveRebase(ctx context.Context, baseRef string, actions []RebaseAction) error {
	todoFile, err := os.CreateTemp("", "gittui-todo-*")
	if err != nil {
		return err
	}
	defer os.Remove(todoFile.Name())
	if _, err := todoFile.WriteString(BuildTodo(actions)); err != nil {
		return err
	}
	todoFile.Close()

	msgFile, err := os.CreateTemp("", "gittui-msg-*")
	if err != nil {
		return err
	}
	defer os.Remove(msgFile.Name())
	var msgs strings.Builder
	for _, a := range actions {
		if a.NewMsg != "" {
			msgs.WriteString(msgStart + a.Hash + "\n" + a.NewMsg + "\n" + msgEnd + "\n")
		}
	}
	os.WriteFile(msgFile.Name(), []byte(msgs.String()), 0o600)

	self := r.SelfExe
	if self == "" {
		var err error
		if self, err = os.Executable(); err != nil {
			return err
		}
	}
	r.Env = append(os.Environ(),
		"GIT_SEQUENCE_EDITOR="+self+" __rebase-todo",
		"GIT_EDITOR="+self+" __commit-msg",
		"GITTUI_TODO="+todoFile.Name(),
		"GITTUI_MSG="+msgFile.Name(),
	)
	defer func() { r.Env = nil }()

	_, err = r.run(ctx, "rebase", "-i", "--autostash", baseRef)
	return err
}
