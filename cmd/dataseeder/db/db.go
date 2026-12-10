package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb/azuread"
)

type Repo struct {
	conn       *sql.DB
	Users      UserRepo
	Privileges PrivilegesRepo
}

func SetUpDB(dsn string) (*Repo, error) {

	db, err := connectToDb(dsn)
	if err != nil {
		return nil, err
	}

	return &Repo{
		Privileges: PrivilegesRepo{db: db},
		Users:      UserRepo{db: db},
		conn:       db,
	}, nil
}

func connectToDb(dsn string) (*sql.DB, error) {
	db, err := sql.Open("azuresql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		cerr := db.Close()
		if cerr != nil {
			return nil, cerr
		}
		return nil, err
	}

	err = grantSelfHgAdmin(context.Background(), db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func grantSelfHgAdmin(ctx context.Context, conn *sql.DB) (err error) {
	var userName string
	var isMember sql.NullInt32

	if err := conn.QueryRowContext(ctx,
		`SELECT USER_NAME(), IS_MEMBER('privileged_app_user')`,
	).Scan(&userName, &isMember); err != nil {
		return fmt.Errorf("lookup current user: %w", err)
	}

	// return early if dbo or already member of privileged_app_user
	if userName == "dbo" || isMember.Valid && isMember.Int32 == 1 {
		return nil
	}

	// ALTER ROLE can't take a parameter for the member name, so build the
	// statement dynamically and quote the identifier safely.
	const addSQL = `
DECLARE @sql nvarchar(max) =
    N'ALTER ROLE privileged_app_user ADD MEMBER ' + QUOTENAME(USER_NAME()) + N';';
EXEC sys.sp_executesql @sql;`

	if _, err := conn.ExecContext(ctx, addSQL); err != nil {
		return fmt.Errorf("add %q to privileged_app_user: %w", userName, err)
	}

	// Verify the membership took effect on this session.
	if err := conn.QueryRowContext(ctx,
		`SELECT IS_MEMBER('privileged_app_user')`,
	).Scan(&isMember); err != nil {
		return fmt.Errorf("verify privileged_app_user membership: %w", err)
	}
	if !isMember.Valid || isMember.Int32 != 1 {
		return fmt.Errorf("added %q to privileged_app_user but IS_MEMBER still returns 0; try a fresh connection", userName)
	}

	return nil
}
