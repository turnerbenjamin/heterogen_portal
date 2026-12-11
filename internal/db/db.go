package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	_ "github.com/microsoft/go-mssqldb/azuread"
	"github.com/turnerbenjamin/heterogen_portal/internal/db/queries"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
)

type Database struct {
	standardPool   *sql.DB
	privilegedPool *sql.DB
}

func SetUpDB(appSettings *etc.AppSettings) (*Database, error) {
	// Use a single shared connection when running locally.
	if appSettings.IsRunningLocally {
		dsn := buildDefaultConnectionString(
			appSettings.SqlServerAddress,
			appSettings.SqlServerDatabaseName,
		)

		db, err := connectToDb(dsn)
		if err != nil {
			return nil, err
		}

		return &Database{
			standardPool:   db,
			privilegedPool: db,
		}, nil
	}

	var (
		db   Database
		mu   sync.Mutex
		errs []error
		wg   sync.WaitGroup
	)

	// Get standard pool
	wg.Go(func() {
		connection, err := connectToDb(buildUmiConnectionString(
			appSettings.SqlServerAddress,
			appSettings.SqlServerDatabaseName,
			appSettings.StandardAppUmi,
		))

		mu.Lock()
		defer mu.Unlock()

		if err != nil {
			errs = append(errs, fmt.Errorf(
				"unable to connect with standard app umi: %w",
				err,
			))
			return
		}

		db.standardPool = connection
	})

	// Get privileged pool
	wg.Go(func() {
		connection, err := connectToDb(buildUmiConnectionString(
			appSettings.SqlServerAddress,
			appSettings.SqlServerDatabaseName,
			appSettings.PrivilegedAppUmi,
		))

		mu.Lock()
		defer mu.Unlock()

		if err != nil {
			errs = append(errs, fmt.Errorf("unable to connect with privileged app umi: %w", err))
			return
		}

		db.privilegedPool = connection
	})

	wg.Wait()
	if len(errs) > 0 {
		return nil, errors.Join(append(errs, db.Close())...)
	}

	return &db, nil
}

func buildUmiConnectionString(
	serverAddress string,
	dbName string,
	clientId string,
) string {
	params := url.Values{}
	params.Set("database", dbName)
	params.Set("fedauth", "ActiveDirectoryManagedIdentity")
	params.Set("user id", clientId)
	params.Set("encrypt", "true")
	params.Set("TrustServerCertificate", "false")

	return serverAddress + "?" + params.Encode()
}

func buildDefaultConnectionString(
	serverAddress string,
	dbName string,
) string {
	params := url.Values{}
	params.Set("database", dbName)
	params.Set("fedauth", "ActiveDirectoryDefault")
	params.Set("encrypt", "true")
	params.Set("TrustServerCertificate", "false")

	return serverAddress + "?" + params.Encode()
}

func connectToDb(dsn string) (*sql.DB, error) {
	db, err := sql.Open("azuresql", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}

	return db, nil
}

func (db *Database) Close() error {
	errs := []error{}

	if db.standardPool != nil {
		err := db.standardPool.Close()
		if err != nil {
			errs = append(errs, err)
		}
	}

	if db.privilegedPool != nil && db.privilegedPool != db.standardPool {
		err := db.privilegedPool.Close()
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) != 0 {
		return errors.Join(errs...)
	}
	return nil
}

func (db *Database) ExecContext(
	ctx context.Context,
	query queries.PublicQuery,
	args ...any,
) (sql.Result, error) {
	return db.standardPool.ExecContext(
		ctx,
		query.Str(),
		args...,
	)
}

func (db *Database) ExecContextAsUser(
	ctx context.Context,
	userId string,
	query queries.ProtectedQueryWithUserContext,
	args ...sql.NamedArg,
) (sql.Result, error) {
	if userId == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	return db.standardPool.ExecContext(
		ctx,
		query.Str(),
		queries.ArgsWithUserNamed(userId, args)...,
	)
}

func (db *Database) ExecContextAsPrivileged(
	ctx context.Context,
	query queries.PrivilegedQuery,
	args ...any,
) (sql.Result, error) {
	return db.privilegedPool.ExecContext(
		ctx,
		query.Str(),
		args...,
	)
}

func (db *Database) QueryContext(
	ctx context.Context,
	query queries.PublicQuery,
	args ...any,
) (*sql.Rows, error) {
	return db.standardPool.QueryContext(
		ctx,
		query.Str(),
		args...,
	)
}

func (db *Database) QueryContextAsUser(
	ctx context.Context,
	userId string,
	query queries.ProtectedQueryWithUserContext,
	args ...sql.NamedArg,
) (*sql.Rows, error) {
	if userId == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	return db.standardPool.QueryContext(
		ctx,
		query.Str(),
		queries.ArgsWithUserNamed(userId, args)...,
	)
}

func (db *Database) QueryContextAsUserWithPositionalArgs(
	ctx context.Context,
	userId string,
	query queries.ProtectedQueryWithUserContext,
	args ...any,
) (*sql.Rows, error) {
	if userId == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	return db.standardPool.QueryContext(
		ctx,
		query.Str(),
		queries.ArgsWithUserPositional(userId, args)...,
	)
}

func (db *Database) QueryContextAsPrivileged(
	ctx context.Context,
	query queries.PrivilegedQuery,
	args ...any,
) (*sql.Rows, error) {
	return db.privilegedPool.QueryContext(
		ctx,
		query.Str(),
		args...,
	)
}

func (db *Database) QueryRowContext(
	ctx context.Context,
	query queries.PublicQuery,
	args ...any,
) *sql.Row {
	return db.standardPool.QueryRowContext(
		ctx,
		query.Str(),
		args...,
	)
}

func (db *Database) QueryRowContextAsUser(
	ctx context.Context,
	userId string,
	query queries.ProtectedQueryWithUserContext,
	args ...sql.NamedArg,
) (*sql.Row, error) {
	if userId == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	return db.standardPool.QueryRowContext(
		ctx,
		query.Str(),
		queries.ArgsWithUserNamed(userId, args)...,
	), nil
}

func (db *Database) QueryRowContextAsPrivileged(
	ctx context.Context,
	query queries.PrivilegedQuery,
	args ...any,
) *sql.Row {
	return db.privilegedPool.QueryRowContext(
		ctx,
		query.Str(),
		args...,
	)
}
