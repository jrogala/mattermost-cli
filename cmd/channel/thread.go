package channel

import (
	"github.com/jrogala/mattermost-cli/internal/cmdutil"
	"github.com/jrogala/mattermost-cli/pkg/ops"
	"github.com/spf13/cobra"
)

var threadTrunc int

func init() {
	threadCmd.Flags().IntVar(&threadTrunc, "truncate", 120, "max chars per message (0 = no truncation)")
	Cmd.AddCommand(threadCmd)
}

var threadCmd = &cobra.Command{
	Use:   "thread <post_id>",
	Short: "Read the whole thread that holds a message.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		messages, err := ops.ReadThread(cmdutil.NewClient(), args[0])
		if err != nil {
			return err
		}
		renderMessages(cmd, messages, threadTrunc)
		return nil
	},
}
