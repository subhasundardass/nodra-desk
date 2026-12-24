package cli

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	_ "modernc.org/sqlite"
)

func newAdminTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db,err:=sql.Open("sqlite","file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err!=nil{t.Fatalf("open sqlite: %v",err)}
	if err:=database.MigrateFramework(context.Background(),db,"sqlite");err!=nil{
		_ = db.Close()
		t.Fatalf("migrate framework schema: %v",err)
	}
	t.Cleanup(func(){_ = db.Close()})
	return db
}

func TestNormalizeAdminEmail(t *testing.T) {
	got,err:=normalizeAdminEmail(" Admin@Example.com ")
	if err!=nil{t.Fatalf("normalizeAdminEmail returned error: %v",err)}
	if got!="admin@example.com"{t.Fatalf("normalizeAdminEmail() = %q, want %q",got,"admin@example.com")}
	for _,input:=range []string{"","not-an-email","Admin <admin@example.com>","admin@example.com\nother@example.com"}{
		if _,err:=normalizeAdminEmail(input);err==nil{t.Errorf("normalizeAdminEmail(%q) expected an error",input)}
	}
}

func TestReadAdminPassword(t *testing.T) {
	got,err:=readAdminPassword(strings.NewReader("  valid pass  \n"))
	if err!=nil{t.Fatalf("readAdminPassword returned error: %v",err)}
	if got!="  valid pass  "{t.Fatalf("readAdminPassword() = %q; password whitespace should be preserved",got)}
	for _,input:=range []string{"","short\n","valid-pass\nsecond-line\n"}{
		if _,err:=readAdminPassword(strings.NewReader(input));err==nil{t.Errorf("readAdminPassword(%q) expected an error",input)}
	}
}

func TestCreateFirstAdministrator(t *testing.T) {
	ctx:=context.Background()
	db:=newAdminTestDB(t)
	if err:=createFirstAdministrator(ctx,db,"sqlite","admin@example.com","System Admin","test-password-hash");err!=nil{
		t.Fatalf("create first Administrator: %v",err)
	}
	var name,passwordHash string
	var active bool
	if err:=db.QueryRowContext(ctx,"SELECT name,password_hash,active FROM users WHERE email=?","admin@example.com").Scan(&name,&passwordHash,&active);err!=nil{
		t.Fatalf("find created Administrator: %v",err)
	}
	if name!="System Admin"||!active||passwordHash!="test-password-hash"{t.Fatalf("unexpected Administrator account: name=%q active=%v password_hash_set=%v",name,active,passwordHash!="")}
	var roleCount int
	if err:=db.QueryRowContext(ctx,`SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id=ur.role_id
		JOIN users u ON u.id=ur.user_id WHERE u.email=? AND r.name=?`,"admin@example.com",administratorRoleName).Scan(&roleCount);err!=nil{t.Fatal(err)}
	if roleCount!=1{t.Fatalf("expected Administrator role assignment, got %d",roleCount)}
}

func TestCreateFirstAdministratorRejectsExistingUser(t *testing.T) {
	ctx:=context.Background()
	db:=newAdminTestDB(t)
	_,err:=db.ExecContext(ctx,`INSERT INTO users (name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
		VALUES ('Existing','existing@example.com','','UTC','en','','existing-password-hash',TRUE,?)`,time.Now().UTC())
	if err!=nil{t.Fatalf("create existing user: %v",err)}
	err=createFirstAdministrator(ctx,db,"sqlite","admin@example.com","Administrator","test-password-hash")
	if err==nil||!strings.Contains(err.Error(),"an account already exists"){t.Fatalf("expected existing-account rejection, got %v",err)}
	var roleCount int
	if err:=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM roles").Scan(&roleCount);err!=nil{t.Fatal(err)}
	if roleCount!=0{t.Fatalf("rejected bootstrap should not create roles, got %d",roleCount)}
}

func TestResetAdministratorPasswordRevokesSessions(t *testing.T) {
	ctx:=context.Background()
	db:=newAdminTestDB(t)
	roleResult,err:=db.ExecContext(ctx,"INSERT INTO roles (name,permissions) VALUES (?,?)",administratorRoleName,"[]")
	if err!=nil{t.Fatalf("create Administrator role: %v",err)}
	roleID,_:=roleResult.LastInsertId()
	userResult,err:=db.ExecContext(ctx,`INSERT INTO users (name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
		VALUES ('Administrator','admin@example.com','','UTC','en','','old-password-hash',TRUE,?)`,time.Now().UTC())
	if err!=nil{t.Fatalf("create Administrator user: %v",err)}
	userID,_:=userResult.LastInsertId()
	if _,err:=db.ExecContext(ctx,"INSERT INTO user_roles (user_id,role_id) VALUES (?,?)",userID,roleID);err!=nil{t.Fatal(err)}
	if _,err:=db.ExecContext(ctx,"INSERT INTO sessions (token_hash,expires_at,created_at,user_sessions) VALUES (?,?,?,?)",
		"existing-session-token-hash",time.Now().Add(time.Hour),time.Now().UTC(),userID);err!=nil{t.Fatal(err)}
	if err:=resetAdministratorPassword(ctx,db,"sqlite","admin@example.com","new-password-hash");err!=nil{
		t.Fatalf("reset Administrator password: %v",err)
	}
	var updated string
	if err:=db.QueryRowContext(ctx,"SELECT password_hash FROM users WHERE id=?",userID).Scan(&updated);err!=nil{t.Fatal(err)}
	if updated!="new-password-hash"{t.Fatal("Administrator password hash was not updated")}
	var sessionCount int
	if err:=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM sessions WHERE user_sessions=?",userID).Scan(&sessionCount);err!=nil{t.Fatal(err)}
	if sessionCount!=0{t.Fatalf("expected all Administrator sessions to be revoked, got %d",sessionCount)}
}

func TestResetAdministratorPasswordRejectsNonAdministrator(t *testing.T) {
	ctx:=context.Background()
	db:=newAdminTestDB(t)
	roleResult,err:=db.ExecContext(ctx,"INSERT INTO roles (name,permissions) VALUES (?,?)","Sales","[]")
	if err!=nil{t.Fatal(err)}
	roleID,_:=roleResult.LastInsertId()
	userResult,err:=db.ExecContext(ctx,`INSERT INTO users (name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
		VALUES ('User','user@example.com','','UTC','en','','old-password-hash',TRUE,?)`,time.Now().UTC())
	if err!=nil{t.Fatal(err)}
	userID,_:=userResult.LastInsertId()
	if _,err:=db.ExecContext(ctx,"INSERT INTO user_roles (user_id,role_id) VALUES (?,?)",userID,roleID);err!=nil{t.Fatal(err)}
	err=resetAdministratorPassword(ctx,db,"sqlite","user@example.com","new-password-hash")
	if err==nil||!strings.Contains(err.Error(),"does not have the Administrator role"){t.Fatalf("expected non-Administrator rejection, got %v",err)}
	var unchanged string
	if err:=db.QueryRowContext(ctx,"SELECT password_hash FROM users WHERE id=?",userID).Scan(&unchanged);err!=nil{t.Fatal(err)}
	if unchanged!="old-password-hash"{t.Fatal("non-Administrator password was changed")}
}
