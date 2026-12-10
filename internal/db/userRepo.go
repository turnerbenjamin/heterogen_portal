package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"

	"github.com/turnerbenjamin/heterogen_portal/internal/model"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
)

type Crypt interface {
	GenerateFromPassword(password []byte, cost int) ([]byte, error)
	CompareHashAndPassword(hashed, password []byte) error
}

type UserRepo struct {
	db         *Database
	statements map[statementKey]Query
}

type statementKey = int

const (
	STMT_KEY_UPSERT_USER statementKey = iota
	STMT_KEY_RETRIEVE_USER_BY_ID
	STMT_KEY_RETRIEVE_USER_BY_OID
)

const (
	SQL_SERVER_ERR_UNIQUE_CONSTRAINT = 2627
	SQL_SERVER_ERR_UNIQUE_INDEX      = 2601
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrGivenNameEmpty   = errors.New("given name cannot be empty")
	ErrFamilyNameEmpty  = errors.New("family name cannot be empty")
	ErrDisplayNameEmpty = errors.New("user name cannot be empty")
	ErrEmailEmpty       = errors.New("email cannot be empty")
	ErrGivenNameTooLong = fmt.Errorf(
		"given cannot exceed %d chars",
		model.MaxLenUsersGivenName,
	)
	ErrFamilyNameTooLong = fmt.Errorf(
		"family name cannot exceed %d chars",
		model.MaxLenUsersFamilyName,
	)
	ErrDisplayNameTooLong = fmt.Errorf(
		"user name cannot exceed %d chars",
		model.MaxLenUsersDisplayName,
	)
	ErrEmailTooLong = fmt.Errorf(
		"email cannot exceed %d chars",
		model.MaxLenUsersEmailAddress,
	)
)

func BuildUserRepo(db *Database) *UserRepo {
	return &UserRepo{
		db:         db,
		statements: make(map[statementKey]Query),
	}
}

func (r *UserRepo) UpsertUser(
	ctx context.Context,
	oid string,
	givenName string,
	familyName string,
	displayName string,
	emailAddress string,
) (*resources.UsersModel, error) {

	var err error
	id := uuid.NewV4().String()

	upsertUserQuery := NewQuery(`
				BEGIN TRAN;
				BEGIN TRY
				DECLARE @out TABLE (
					id NVARCHAR(36),
					oid NVARCHAR(36),
					given_name NVARCHAR(64),
					family_name NVARCHAR(64),
					display_name NVARCHAR(128),
					email_address NVARCHAR(320),
					created_at DATETIME2,
					modified_at DATETIME2
				);

				-- try update
				UPDATE hg.users
				SET 
					given_name = @givenName, 
					family_name = @familyName, 
					display_name = @displayName, 
					email_address = @emailAddress, 
					modified_at = SYSUTCDATETIME()
				OUTPUT 
					inserted.id, 
					inserted.oid, 
					inserted.given_name, 
					inserted.family_name, 
					inserted.display_name, 
					inserted.email_address, 
					inserted.created_at, 
					inserted.modified_at INTO @out
				WHERE oid = @oid;

				IF @@ROWCOUNT = 0
				BEGIN
				-- insert if not found
				INSERT INTO hg.users (
					id, 
					oid, 
					given_name, 
					family_name, 
					display_name, 
					email_address, 
					created_at, 
					modified_at
				)
				OUTPUT 
					inserted.id, 
					inserted.oid, 
					inserted.given_name, 
					inserted.family_name, 
					inserted.display_name, 
					inserted.email_address, 
					inserted.created_at, 
					inserted.modified_at INTO @out
				VALUES (
					@id, 
					@oid, 
					@givenName, 
					@familyName, 
					@displayName, 
					@emailAddress, 
					SYSUTCDATETIME(), 
					SYSUTCDATETIME());
				END

				SELECT id, oid, given_name, family_name, display_name, email_address, created_at, modified_at FROM @out;

				COMMIT TRAN;
				END TRY
				BEGIN CATCH
					IF @@TRANCOUNT > 0
						ROLLBACK TRAN;
					THROW;
				END CATCH;
				`)

	err = r.preCheckConstraintViolations(givenName, familyName, displayName, emailAddress)
	if err != nil {
		return nil, err
	}

	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		upsertUserQuery,
		sql.Named("id", id),
		sql.Named("oid", oid),
		sql.Named("givenName", givenName),
		sql.Named("familyName", familyName),
		sql.Named("displayName", displayName),
		sql.Named("emailAddress", emailAddress),
	)

	return parseUserFromQueryResponse(row)
}

func (r *UserRepo) RetrieveUserById(
	ctx context.Context,
	id string,
) (*resources.UsersModel, error) {
	return r.retrieveUser(ctx, STMT_KEY_RETRIEVE_USER_BY_ID, id)
}

func (r *UserRepo) RetrieveUserByOid(
	ctx context.Context,
	oid string,
) (*resources.UsersModel, error) {
	return r.retrieveUser(ctx, STMT_KEY_RETRIEVE_USER_BY_OID, oid)
}

func (r *UserRepo) retrieveUser(
	ctx context.Context,
	statementKey statementKey,
	identifier string,
) (*resources.UsersModel, error) {
	if statementKey != STMT_KEY_RETRIEVE_USER_BY_ID &&
		statementKey != STMT_KEY_RETRIEVE_USER_BY_OID {
		return nil, errors.New("unsupported statement key")
	}

	if _, ok := r.statements[STMT_KEY_RETRIEVE_USER_BY_ID]; !ok {
		r.statements[STMT_KEY_RETRIEVE_USER_BY_ID] = NewQuery(
			`
				SELECT id, oid, given_name, family_name, display_name, email_address, created_at, modified_at
			 	FROM hg.users WHERE id = @identifier
				`,
		)
	}

	if _, ok := r.statements[STMT_KEY_RETRIEVE_USER_BY_OID]; !ok {
		r.statements[STMT_KEY_RETRIEVE_USER_BY_ID] = NewQuery(
			`
				SELECT id, oid, given_name, family_name, display_name, email_address, created_at, modified_at
			 	FROM hg.users WHERE id = @identifier
				`,
		)
	}

	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		r.statements[statementKey],
		sql.Named("identifier", identifier),
	)

	return parseUserFromQueryResponse(row)
}

func parseUserFromQueryResponse(res *sql.Row) (*resources.UsersModel, error) {
	u := &resources.UsersModel{}
	err := res.Scan(
		&u.Id,
		&u.Oid,
		&u.GivenName,
		&u.FamilyName,
		&u.DisplayName,
		&u.EmailAddress,
		&u.CreatedAt,
		&u.ModifiedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}

	return u, err
}

func (r *UserRepo) preCheckConstraintViolations(givenName, familyName, displayName, email string) error {
	givenNameLen := len(givenName)
	if givenNameLen == 0 {
		return ErrGivenNameEmpty
	}
	if givenNameLen > model.MaxLenUsersGivenName {
		return ErrGivenNameTooLong
	}

	familyNameLen := len(familyName)
	if familyNameLen == 0 {
		return ErrFamilyNameEmpty
	}
	if familyNameLen > model.MaxLenUsersFamilyName {
		return ErrFamilyNameTooLong
	}

	displayNameLen := len(displayName)
	if displayNameLen == 0 {
		return ErrDisplayNameEmpty
	}
	if displayNameLen > model.MaxLenUsersDisplayName {
		return ErrDisplayNameTooLong
	}

	emailLen := len(email)
	if emailLen == 0 {
		return ErrEmailEmpty
	}
	if emailLen > model.MaxLenUsersEmailAddress {
		return ErrEmailTooLong
	}

	return nil
}
