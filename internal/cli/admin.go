package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"github.com/incurl/nodra-desk/internal/app"
	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newAdminCommand() *cobra.Command {
	admin := &cobra.Command{
		Use:   "admin",
		Short: "Manage the initial application administrator",
	}

	admin.AddCommand(&cobra.Command{
		Use:   "create",
		Short: "Create the first Administrator account",
		Long:  "Create the first Administrator account using the configured database. The password is entered without echo and is never accepted as a command-line argument.",
		Args:  cobra.NoArgs,
		RunE:  runCreateAdministrator,
	})
	return admin
}

func runCreateAdministrator(cmd *cobra.Command, _ []string) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("administrator creation requires an interactive terminal")
	}

	cfg, err := config.Load(os.Getenv("NODRA_DESK_CONFIG"))
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	db, err := database.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// Runtime initialization publishes the built-in DocType and seeds the
	// standard roles and Administrator permissions before creating the user.
	if _, err := app.NewRuntime(ctx, db); err != nil {
		return fmt.Errorf("initialize application runtime: %w", err)
	}

	reader := bufio.NewReader(cmd.InOrStdin())
	fmt.Fprint(cmd.OutOrStdout(), "Administrator email: ")
	email, err := reader.ReadString('\n')
	if err != nil && len(email) == 0 {
		return fmt.Errorf("read email: %w", err)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, parseErr := mail.ParseAddress(email)
	if parseErr != nil || parsed.Address != email {
		return errors.New("enter a valid email address")
	}

	fmt.Fprint(cmd.OutOrStdout(), "Password (minimum 12 characters): ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(cmd.OutOrStdout())
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	defer clear(password)

	fmt.Fprint(cmd.OutOrStdout(), "Confirm password: ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(cmd.OutOrStdout())
	if err != nil {
		return fmt.Errorf("confirm password: %w", err)
	}
	defer clear(confirmation)

	if !bytes.Equal(password, confirmation) {
		return errors.New("passwords do not match")
	}

	if err := platformauth.BootstrapAdministrator(ctx, db.Client(), email, string(password)); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Administrator account created for %s. You can now sign in.\n", email)
	return nil
}
