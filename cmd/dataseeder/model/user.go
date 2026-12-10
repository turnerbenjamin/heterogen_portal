package model

import (
	"time"

	mssql "github.com/microsoft/go-mssqldb"
)

type User struct {
	Id           mssql.UniqueIdentifier `json:"id"`
	Oid          mssql.UniqueIdentifier `json:"oid"`
	DisplayName  string                 `json:"display_name"`
	EmailAddress string                 `json:"email_address"`
	FamilyName   string                 `json:"family_name"`
	GivenName    string                 `json:"given_name"`
	ModifiedAt   *time.Time             `json:"modified_at"`
	CreatedAt    *time.Time             `json:"created_at"`
}
