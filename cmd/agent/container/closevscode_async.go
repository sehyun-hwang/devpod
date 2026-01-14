package container

import (
	"encoding/json"

	"github.com/skevetter/devpod/cmd/flags"
	"github.com/skevetter/devpod/pkg/compress"
	"github.com/skevetter/devpod/pkg/devcontainer/config"
	"github.com/skevetter/devpod/pkg/ide/closevscode"
	"github.com/skevetter/log"
	"github.com/spf13/cobra"
)

// CloseVSCodeAsyncCmd holds the cmd flags
type CloseVSCodeAsyncCmd struct {
	*flags.GlobalFlags

	SetupInfo string
}

// NewCloseVSCodeAsyncCmd creates a new command
func NewCloseVSCodeAsyncCmd() *cobra.Command {
	cmd := &CloseVSCodeAsyncCmd{}
	vsCodeAsyncCmd := &cobra.Command{
		Use:   "closevscode-async",
		Short: "Starts closevscode",
		Args:  cobra.NoArgs,
		RunE:  cmd.Run,
	}
	vsCodeAsyncCmd.Flags().StringVar(&cmd.SetupInfo, "setup-info", "", "The container setup info")
	_ = vsCodeAsyncCmd.MarkFlagRequired("setup-info")
	return vsCodeAsyncCmd
}

// Run runs the command logic
func (cmd *CloseVSCodeAsyncCmd) Run(_ *cobra.Command, _ []string) error {
	log.Default.Debugf("Start setting up container...")
	decompressed, err := compress.Decompress(cmd.SetupInfo)
	if err != nil {
		return err
	}

	setupInfo := &config.Result{}
	err = json.Unmarshal([]byte(decompressed), setupInfo)
	if err != nil {
		return err
	}

	// install IDE
	err = setupCloseVSCodeExtensions(setupInfo, log.Default)
	if err != nil {
		return err
	}

	return nil
}

func setupCloseVSCodeExtensions(setupInfo *config.Result, log log.Logger) error {
	vsCodeConfiguration := config.GetVSCodeConfiguration(setupInfo.MergedConfig)
	user := config.GetRemoteUser(setupInfo)
	return closevscode.NewCloseVSCodeServer(vsCodeConfiguration.Extensions, "", user, "", "", nil, log).InstallExtensions()
}
