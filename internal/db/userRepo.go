package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"

	"github.com/turnerbenjamin/heterogen_portal/internal/db/queries"
	"github.com/turnerbenjamin/heterogen_portal/internal/model"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
)

type Crypt interface {
	GenerateFromPassword(password []byte, cost int) ([]byte, error)
	CompareHashAndPassword(hashed, password []byte) error
}

type UserRepo struct {
	db *Database
}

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
		db: db,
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

	err = r.preCheckConstraintViolations(givenName, familyName, displayName, emailAddress)
	if err != nil {
		return nil, err
	}

	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		queries.UsersUpsertPrivileged,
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
	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		queries.UsersRetrieveByIdPrivileged,
		sql.Named("id", id),
	)

	return parseUserFromQueryResponse(row)
}

func (r *UserRepo) RetrieveUserByOid(
	ctx context.Context,
	oid string,
) (*resources.UsersModel, error) {

	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		queries.UsersRetrieveByIdPrivileged,
		sql.Named("oid", oid),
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
