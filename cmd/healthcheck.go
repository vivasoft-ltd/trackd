package cmd

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/vivasoft-ltd/trackd/config"

	"github.com/spf13/cobra"
)

const healthcheckTimeout = 3 * time.Second

func NewHealthcheckCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "healthcheck",
		Short: "Check that the server is accepting connections",
		Args:  cobra.NoArgs,
		RunE:  runHealthcheck,
	}
}

func runHealthcheck(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(os.Getenv(config.ConfigEnv))
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), healthcheckTimeout)
	defer cancel()

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.App.Port))
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("healthcheck %s: %w", addr, err)
	}
	return conn.Close()
}
