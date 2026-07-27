package cmd

import (
	ext "github.com/linuxsuren/api-testing/pkg/extension"
	"github.com/linuxsuren/atest-ext-store-ros2/pkg"
	"github.com/spf13/cobra"
)

// NewRootCommand returns the root Command
func NewRootCommand() (c *cobra.Command) {
	opt := &options{
		Extension: ext.NewExtension("ros2", "store", 7074),
	}
	c = &cobra.Command{
		Use:   opt.GetFullName(),
		Short: "A store extension for ROS2",
		RunE:  opt.runE,
	}
	opt.AddFlags(c.Flags())
	return
}

type options struct {
	*ext.Extension
}

func (o *options) runE(c *cobra.Command, _ []string) (err error) {
	remoteServer := pkg.NewRemoteServer()
	err = ext.CreateRunner(o.Extension, c, remoteServer)
	return
}
