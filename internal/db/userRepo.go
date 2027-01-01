package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	"github.com/turnerbenjamin/heterogen_portal/internal/db/queries"
	"github.com/turnerbenjamin/heterogen_portal/internal/model"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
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

type UserAndPermissions struct {
	User                *entities.UsersModel                `json:"user"`
	ResourcePermissions []permissions.ResourcePermissionKey `json:"resource-permissions"`
	MiscPermissions     []permissions.MiscPermissionKey     `json:"misc-permissions"`
}

func (r *UserRepo) UpsertUser(
	ctx context.Context,
	oid string,
	givenName string,
	familyName string,
	displayName string,
	emailAddress string,
) (*UserAndPermissions, error) {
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

	rowBytes := []byte{}
	if err := row.Scan(&rowBytes); err != nil {
		return nil, err
	}

	var out *UserAndPermissions
	if err := json.Unmarshal(rowBytes, &out); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *UserRepo) FetchUserWithPermissions(
	ctx context.Context,
	id string,
) (*UserAndPermissions, error) {

	row := r.db.QueryRowContextAsPrivileged(
		ctx,
		queries.UsersFetchwithpermissionsPrivileged,
		sql.Named("id", id),
	)

	rowBytes := []byte{}
	if err := row.Scan(&rowBytes); err != nil {
		return nil, err
	}

	var out *UserAndPermissions
	if err := json.Unmarshal(rowBytes, &out); err != nil {
		return nil, err
	}

	return out, nil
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
