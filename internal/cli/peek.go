package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/polarity-dev/mestiere/internal/project"
	"github.com/polarity-dev/mestiere/internal/registry"
)

// errPeekUnconfirmed stops an agent from reading a skill from a registry
// nobody configured until the user agrees in the conversation.
var errPeekUnconfirmed = errors.New("peek from a registry that isn't configured needs confirmation; ask the user, then rerun with --yes")

func (a *app) peekCmd() *cobra.Command {
	var ref string
	var yes bool
	cmd := &cobra.Command{
		Use:   "peek <registry | url> <skill>",
		Short: "Print a skill for this conversation without installing it",
		Long: "peek writes one skill to the cache, outside every skills folder, and prints its folder, " +
			"its files and its SKILL.md. Nothing is installed and skills.yaml doesn't change, so the skill " +
			"reaches only the agent that reads the output. A registry that this project or the global " +
			"manifest doesn't list, by name or URL, needs confirmation or --yes.",
		Example: `  mestiere peek polarity frontend/forms
  mestiere peek --yes https://github.com/acme/agent-skills code-review`,
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: a.completeRegistryArg,
		RunE: func(_ *cobra.Command, args []string) error {
			src, err := project.FindPeekSource(a.dir, args[0], ref)
			if err != nil {
				return err
			}
			if !src.Configured && !yes {
				if err := a.confirmPeek(src.URL()); err != nil {
					return err
				}
			}
			var pk *project.Peeked
			if err := a.busy("Reading the skill", func() (err error) { pk, err = src.Peek(args[1]); return }); err != nil {
				return err
			}
			body, err := os.ReadFile(filepath.Join(pk.Dir, "SKILL.md"))
			if err != nil {
				return err
			}
			fmt.Fprintf(a.out, "skill: %s from %s at %s\n", pk.Spec, pk.URL, registry.Short(pk.Commit))
			fmt.Fprintf(a.out, "folder: %s\n", pk.Dir)
			fmt.Fprintln(a.out, "Not installed. Read the files SKILL.md mentions from the folder above.")
			fmt.Fprintln(a.out, "files:")
			for _, f := range pk.Files {
				fmt.Fprintf(a.out, "  %s\n", f)
			}
			fmt.Fprintf(a.out, "\n%s", body)
			return nil
		},
	}
	cmd.Flags().StringVar(&ref, "ref", "", "branch, tag or commit to read (default: the configured ref, or the default branch)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "read from a registry that isn't configured without asking")
	return cmd
}

// confirmPeek asks a person before an unconfigured registry's skill is read.
// Without a person it prints the warning and fails, so the agent asks in chat.
func (a *app) confirmPeek(url string) error {
	warning := fmt.Sprintf("%s isn't a registry configured in this project or globally; "+
		"its skill goes into the agent's context unreviewed, including any commands or scripts it asks to run", url)
	if !a.human() {
		fmt.Fprintln(a.err, a.warnLine(warning))
		return errPeekUnconfirmed
	}
	ok := false
	if err := huh.NewConfirm().Title("Read a skill from a registry you haven't configured?").
		Description(warning).Affirmative("Read it").Negative("Cancel").Value(&ok).Run(); err != nil {
		return err
	}
	if !ok {
		return huh.ErrUserAborted
	}
	return nil
}
