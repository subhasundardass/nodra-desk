package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/user"
)

// BootstrapAdministrator creates the first Administrator account. It refuses
// to run when an Administrator account already exists.
func BootstrapAdministrator(ctx context.Context, client *ent.Client, email, password string) error {
	if client == nil {
		return errors.New("database client is required")
	}

	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return errors.New("a valid email address is required")
	}


	tx, err := client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin administrator bootstrap: %w", err)
	}
	defer tx.Rollback()

	adminRole, err := tx.Role.Query().Where(role.NameEQ("Administrator")).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return errors.New("Administrator role does not exist; initialize the application runtime first")
		}
		return fmt.Errorf("find Administrator role: %w", err)
	}

	hasAdministrator, err := tx.User.Query().
		Where(user.HasRolesWith(role.NameEQ("Administrator"))).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("check existing Administrator account: %w", err)
	}
	if hasAdministrator {
		return errors.New("an Administrator account already exists; bootstrap is only available once")
	}

	exists, err := tx.User.Query().Where(user.EmailEQ(email)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check existing user: %w", err)
	}
	if exists {
		return fmt.Errorf("a user with email %q already exists", email)
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}

	if _, err := tx.User.Create().
		SetEmail(email).
		SetPasswordHash(passwordHash).
		SetActive(true).
		AddRoles(adminRole).
		Save(ctx); err != nil {
		return fmt.Errorf("create Administrator account: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("save Administrator account: %w", err)
	}
	return nil
}
