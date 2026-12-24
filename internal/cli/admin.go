package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"os"
	"strings"
	"time"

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
		Long:  "Create the first user and assign the Administrator role. This command refuses to run when the database already contains a user.",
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

			if err := createFirstAdministrator(cmd.Context(), db.SQLDB(), db.Dialect(), normalizedEmail, strings.TrimSpace(name), passwordHash); err != nil {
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

			if err := resetAdministratorPassword(cmd.Context(), db.SQLDB(), db.Dialect(), normalizedEmail, passwordHash); err != nil {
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

func createFirstAdministrator(ctx context.Context, db *sql.DB, dialect, email, name, passwordHash string) error {
	if db == nil { return errors.New("database is required") }
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil { return fmt.Errorf("begin serializable Administrator creation transaction: %w", err) }
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("check existing users: %w", err)
	}
	if count != 0 {
		return errors.New("an account already exists; use 'nodra admin reset-password' to recover an Administrator account")
	}
	var roleID int64
	err = tx.QueryRowContext(ctx, bindCLI(dialect, "SELECT id FROM roles WHERE name = ?"), administratorRoleName).Scan(&roleID)
	if errors.Is(err, sql.ErrNoRows) {
		if dialect == "postgres" {
			err = tx.QueryRowContext(ctx, "INSERT INTO roles (name, permissions) VALUES ($1, $2) RETURNING id", administratorRoleName, "[]").Scan(&roleID)
		} else {
			var result sql.Result
			result, err = tx.ExecContext(ctx, "INSERT INTO roles (name, permissions) VALUES (?, ?)", administratorRoleName, "[]")
			if err == nil { roleID, err = result.LastInsertId() }
		}
		if err != nil { return fmt.Errorf("create Administrator role: %w", err) }
	} else if err != nil {
		return fmt.Errorf("find Administrator role: %w", err)
	}
	if name == "" { name = administratorRoleName }
	now := time.Now().UTC()
	var userID int64
	if dialect == "postgres" {
		err = tx.QueryRowContext(ctx, `INSERT INTO users
			(name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
			VALUES ($1,$2,'','UTC','en','',$3,TRUE,$4) RETURNING id`, name,email,passwordHash,now).Scan(&userID)
	} else {
		var result sql.Result
		result,err=tx.ExecContext(ctx,`INSERT INTO users
			(name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
			VALUES (?,?, '', 'UTC','en','',?,TRUE,?)`,name,email,passwordHash,now)
		if err==nil{userID,err=result.LastInsertId()}
	}
	if err != nil { return fmt.Errorf("create Administrator user: %w", err) }
	if _,err:=tx.ExecContext(ctx,bindCLI(dialect,"INSERT INTO user_roles (user_id,role_id) VALUES (?,?)"),userID,roleID);err!=nil{
		return fmt.Errorf("assign Administrator role: %w",err)
	}
	if err:=tx.Commit();err!=nil{return fmt.Errorf("commit Administrator creation: %w",err)}
	return nil
}

func resetAdministratorPassword(ctx context.Context, db *sql.DB, dialect, email, passwordHash string) error {
	if db == nil { return errors.New("database is required") }
	tx,err:=db.BeginTx(ctx,nil)
	if err!=nil{return fmt.Errorf("begin Administrator password reset transaction: %w",err)}
	defer tx.Rollback()
	var userID int
	err=tx.QueryRowContext(ctx,bindCLI(dialect,`SELECT u.id FROM users u
		INNER JOIN user_roles ur ON ur.user_id=u.id
		INNER JOIN roles r ON r.id=ur.role_id
		WHERE u.email=? AND r.name=?`),email,administratorRoleName).Scan(&userID)
	if errors.Is(err,sql.ErrNoRows) {
		var exists int
		checkErr:=tx.QueryRowContext(ctx,bindCLI(dialect, "SELECT id FROM users WHERE email=?"),email).Scan(&exists)
		if checkErr==nil{return fmt.Errorf("user %q does not have the Administrator role; password was not changed",email)}
		return fmt.Errorf("Administrator account %q was not found",email)
	}
	if err!=nil{return fmt.Errorf("find Administrator account: %w",err)}
	result,err:=tx.ExecContext(ctx,bindCLI(dialect, "UPDATE users SET password_hash=? WHERE id=?"),passwordHash,userID)
	if err!=nil{return fmt.Errorf("update Administrator password: %w",err)}
	n,err:=result.RowsAffected();if err!=nil{return err};if n==0{return fmt.Errorf("Administrator account %q was not found",email)}
	if _,err:=tx.ExecContext(ctx,bindCLI(dialect, "DELETE FROM sessions WHERE user_sessions=?"),userID);err!=nil{
		return fmt.Errorf("revoke Administrator sessions: %w",err)
	}
	if err:=tx.Commit();err!=nil{return fmt.Errorf("commit Administrator password reset: %w",err)}
	return nil
}

func bindCLI(dialect, query string) string {
	if dialect != "postgres" && dialect != "pgx" { return query }
	var b strings.Builder
	n:=1
	for _,ch:=range query { if ch=='?' { fmt.Fprintf(&b,"$%d",n);n++ } else { b.WriteRune(ch) } }
	return b.String()
}
