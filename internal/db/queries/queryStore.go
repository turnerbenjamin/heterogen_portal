// CODE AUTO GENERATED FROM SQL FILES IN INTERNAL/DB/QUERIES SEE
// CMD/QUERYBUILDER
package queries

import (
	"database/sql"
	"fmt"
)

const (
	setUserParam = "system_userId"
	setUser      = "EXEC sp_set_session_context @key=N'UserId', @value=@" + setUserParam + ";\n"
)

type ProtectedQueryWithUserContext string

func (q ProtectedQueryWithUserContext) Str() string {
	return string(q)
}

type PublicQuery string

func (q PublicQuery) Str() string {
	return string(q)
}

type PrivilegedQuery string

func (q PrivilegedQuery) Str() string {
	return string(q)
}

func NewPublicQuery(q string) PublicQuery {
	return PublicQuery(q)
}

func NewProtectedQueryWithUserContext(q string) ProtectedQueryWithUserContext {
	return ProtectedQueryWithUserContext(setUser + q)
}

func NewPrivilegedQuery(q string) PrivilegedQuery {
	return PrivilegedQuery(q)
}

func ArgsWithUserNamed(userID string, args []sql.NamedArg) []any {
	out := make([]any, len(args)+1)

	out[0] = sql.Named(setUserParam, userID)
	for i, na := range args {
		out[i+1] = na
	}
	return out
}

func ArgsWithUserPositional(userID string, args []any) []any {
	out := make([]any, len(args)+1)

	out[0] = sql.Named(setUserParam, userID)

	for i, arg := range args {
		out[i+1] = sql.Named(
			fmt.Sprintf("p%d", i+1),
			arg,
		)
	}

	return out
}

var UsersRetrieveByIdPrivileged = NewPrivilegedQuery(`SELECT
  id,
  oid,
  given_name,
  family_name,
  display_name,
  email_address,
  created_at,
  modified_at
FROM
  hg.users
WHERE
  id = @id`)
var UsersRetrieveByOidPrivileged = NewPrivilegedQuery(`SELECT
  id,
  oid,
  given_name,
  family_name,
  display_name,
  email_address,
  created_at,
  modified_at
FROM
  hg.users
WHERE
  oid = @oid`)
var UsersUpsertPrivileged = NewPrivilegedQuery(`BEGIN TRAN;

BEGIN TRY DECLARE @out
TABLE (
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
	modified_at = SYSUTCDATETIME() OUTPUT inserted.id,
	inserted.oid,
	inserted.given_name,
	inserted.family_name,
	inserted.display_name,
	inserted.email_address,
	inserted.created_at,
	inserted.modified_at
INTO
	@out
WHERE
	oid = @oid;

IF @@ROWCOUNT = 0 BEGIN
-- insert if not found
INSERT INTO
	hg.users (
		id,
		oid,
		given_name,
		family_name,
		display_name,
		email_address,
		created_at,
		modified_at
	) OUTPUT inserted.id,
	inserted.oid,
	inserted.given_name,
	inserted.family_name,
	inserted.display_name,
	inserted.email_address,
	inserted.created_at,
	inserted.modified_at
INTO
	@out
VALUES
	(
		@id,
		@oid,
		@givenName,
		@familyName,
		@displayName,
		@emailAddress,
		SYSUTCDATETIME(),
		SYSUTCDATETIME()
	);

END
SELECT
	id,
	oid,
	given_name,
	family_name,
	display_name,
	email_address,
	created_at,
	modified_at
FROM
	@out;

COMMIT TRAN;

END TRY BEGIN CATCH IF @@TRANCOUNT > 0 ROLLBACK TRAN;

THROW;

END CATCH;`)
