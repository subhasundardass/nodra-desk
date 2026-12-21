package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"os"
	"strings"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/session"
	"github.com/incurl/nodra-desk/ent/user"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/spf13/cobra"
)

const administratorRoleName = "Administrator"

func newAdminCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin",
		Short: "Create and recover Administrator accounts",
	}
	cmd.AddCommand(newAdminCreateCommand(), newAdminResetPasswordCommand())
	return cmd
}

func newAdminCreateCommand() *cobra.Command {
	var configPath, email, name string
	var passwordStdin bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create the first Administrator account",
		Long: "Create the first user and assign the Administrator role. This command refuses to run when the database already contains a user.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !passwordStdin {
				return errors.New("password input is required; use --password-stdin")
			}
			normalizedEmail, err := normalizeAdminEmail(email)
			if err != nil {
				return err
			}
			password, err := readAdminPassword(cmd.InOrStdin())
			if err != nil {
				return err
			}
			passwordHash, err := platformauth.HashPassword(password)
			if err != nil {
				return err
			}

			_, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			// Ensure the framework's User, Role, and Session tables exist.
			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}

			if err := createFirstAdministrator(cmd.Context(), db.Client(), normalizedEmail, strings.TrimSpace(name), passwordHash); err != nil {
				return err
			}
			cmd.Printf("Created the first Administrator account for %s\n", normalizedEmail)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVar(&email, "email", "", "Email address for the Administrator account")
	cmd.Flags().StringVar(&name, "name", "Administrator", "Display name for the Administrator account")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "Read the password from standard input")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func newAdminResetPasswordCommand() *cobra.Command {
	var configPath, email string
	var passwordStdin bool

	cmd := &cobra.Command{
		Use:   "reset-password",
		Short: "Reset the password for an existing Administrator account",
		Long:  "Replace an existing Administrator account's password and revoke all of its active sessions.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !passwordStdin {
				return errors.New("password input is required; use --password-stdin")
			}
			normalizedEmail, err := normalizeAdminEmail(email)
			if err != nil {
				return err
			}
			password, err := readAdminPassword(cmd.InOrStdin())
			if err != nil {
				return err
			}
			passwordHash, err := platformauth.HashPassword(password)
			if err != nil {
				return err
			}

			_, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}
			if err := resetAdministratorPassword(cmd.Context(), db.Client(), normalizedEmail, passwordHash); err != nil {
				return err
			}
			cmd.Printf("Password reset for Administrator account %s; all existing sessions were revoked.\n", normalizedEmail)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVar(&email, "email", "", "Email address of the Administrator account")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "Read the new password from standard input")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func normalizeAdminEmail(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "\r\n") {
		return "", errors.New("a valid email address is required")
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value || strings.ContainsAny(value, " <>") {
		return "", errors.New("a valid email address is required")
	}
	return strings.ToLower(value), nil
}

func readAdminPassword(input io.Reader) (string, error) {
	value, err := io.ReadAll(input)
	if err != nil {
		return "", fmt.Errorf("read password from standard input: %w", err)
	}
	password := strings.TrimSuffix(string(value), "\n")
	password = strings.TrimSuffix(password, "\r")
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	if strings.ContainsAny(password, "\r\n") {
		return "", errors.New("password input must contain exactly one line")
	}
	if len(password) < 8 {
		return "", errors.New("password must contain at least 8 characters")
	}
	return password, nil
}

func createFirstAdministrator(ctx context.Context, client *ent.Client, email, name, passwordHash string) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin Administrator creation transaction: %w", err)
	}
	defer tx.Rollback()

	count, err := tx.User.Query().Count(ctx)
	if err != nil {
		return fmt.Errorf("check existing users: %w", err)
	}
	if count != 0 {
		return errors.New("an account already exists; use 'nodra admin reset-password' to recover an Administrator account")
	}

	adminRole, err := tx.Role.Query().Where(role.NameEQ(administratorRoleName)).Only(ctx)
	if err != nil {
		if !ent.IsNotFound(err) {
			return fmt.Errorf("find Administrator role: %w", err)
		}
		adminRole, err = tx.Role.Create().SetName(administratorRoleName).Save(ctx)
		if err != nil {
			return fmt.Errorf("create Administrator role: %w", err)
		}
	}

	if name == "" {
		name = administratorRoleName
	}
	_, err = tx.User.Create().
		SetName(name).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		SetActive(true).
		AddRoleIDs(adminRole.ID).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("create Administrator user: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Administrator creation: %w", err)
	}
	return nil
}

func resetAdministratorPassword(ctx context.Context, client *ent.Client, email, passwordHash string) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin Administrator password reset transaction: %w", err)
	}
	defer tx.Rollback()

	account, err := tx.User.Query().
		Where(user.EmailEQ(email)).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return fmt.Errorf("Administrator account %q was not found", email)
		}
		return fmt.Errorf("find Administrator account: %w", err)
	}

	isAdministrator := false
	for _, assignedRole := range account.Edges.Roles {
		if assignedRole.Name == administratorRoleName {
			isAdministrator = true
			break
		}
	}
	if !isAdministrator {
		return fmt.Errorf("user %q does not have the Administrator role; password was not changed", email)
	}

	if _, err := tx.User.UpdateOneID(account.ID).SetPasswordHash(passwordHash).Save(ctx); err != nil {
		return fmt.Errorf("update Administrator password: %w", err)
	}
	if _, err := tx.Session.Delete().
		Where(session.HasUserWith(user.IDEQ(account.ID))).
		Exec(ctx); err != nil {
		return fmt.Errorf("revoke Administrator sessions: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Administrator password reset: %w", err)
	}
	return nil
}
