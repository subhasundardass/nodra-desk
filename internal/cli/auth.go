package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/role"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/spf13/cobra"
)

func newAuthCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "Manage Nodra user authentication"}
	cmd.AddCommand(newAuthBootstrapCommand())
	return cmd
}

func newAuthBootstrapCommand() *cobra.Command {
	var configPath, email string
	var passwordStdin bool
	cmd := &cobra.Command{
		Use: "bootstrap", Short: "Create the first Administrator account",
		Long: "Initialize the first Administrator account. Supply the password through standard input with --password-stdin; this command is disabled after the first user exists.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			email = strings.ToLower(strings.TrimSpace(email))
			if email == "" || !strings.Contains(email, "@") { return fmt.Errorf("a valid --email address is required") }
			if !passwordStdin { return fmt.Errorf("provide the password through stdin and pass --password-stdin") }
			raw, err := io.ReadAll(cmd.InOrStdin())
			if err != nil { return fmt.Errorf("read administrator password: %w", err) }
			password := strings.TrimRight(string(raw), "\r\n")
			passwordHash, err := platformauth.HashPassword(password)
			if err != nil { return err }

			_, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil { return err }
			defer db.Close()
			client := db.Client()
			if err := client.Schema.Create(cmd.Context()); err != nil { return fmt.Errorf("initialize authentication schema: %w", err) }

			tx, err := client.Tx(cmd.Context())
			if err != nil { return fmt.Errorf("begin administrator bootstrap: %w", err) }
			defer tx.Rollback()
			count, err := tx.User.Query().Count(cmd.Context())
			if err != nil { return fmt.Errorf("check existing users: %w", err) }
			if count != 0 { return fmt.Errorf("bootstrap is disabled because %d user(s) already exist", count) }

			adminRole, err := tx.Role.Query().Where(role.NameEQ("Administrator")).Only(cmd.Context())
			if err != nil {
				if !ent.IsNotFound(err) { return fmt.Errorf("find Administrator role: %w", err) }
				adminRole, err = tx.Role.Create().SetName("Administrator").SetPermissions([]string{}).Save(cmd.Context())
				if err != nil { return fmt.Errorf("create Administrator role: %w", err) }
			}
			if _, err := tx.User.Create().SetEmail(email).SetPasswordHash(passwordHash).SetActive(true).AddRoles(adminRole).Save(cmd.Context()); err != nil {
				return fmt.Errorf("create Administrator user: %w", err)
			}
			if err := tx.Commit(); err != nil { return fmt.Errorf("commit Administrator bootstrap: %w", err) }
			cmd.Printf("Created the first Administrator account for %s\n", email)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVar(&email, "email", "", "Administrator email address")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "Read the password from standard input")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}
