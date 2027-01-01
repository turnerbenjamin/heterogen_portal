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

var UsersFetchwithpermissionsPrivileged = NewPrivilegedQuery(`SELECT
  JSON_QUERY(
    (
      SELECT
        u.id,
        u.oid,
        u.given_name,
        u.family_name,
        u.display_name,
        u.email_address,
        u.created_at,
        u.modified_at
      FOR JSON
        PATH,
        WITHOUT_ARRAY_WRAPPER
    )
  ) AS [user],
  -- Resource permissions
  JSON_QUERY(
    CONCAT(
      '[',
      (
        SELECT
          STRING_AGG(CONVERT(VARCHAR(MAX), p.[offset]), ',')
        FROM
          (
            SELECT DISTINCT
              rp.[offset]
            FROM
              hg_system.users_security_roles AS usr
              INNER JOIN hg_system.resource_permission_grants AS rpg ON rpg.security_role_id = usr.security_role_id
              INNER JOIN hg_system.resource_permissions AS rp ON rp.id = rpg.resource_permission_id
            WHERE
              usr.user_id = u.id
          ) AS p
      ),
      ']'
    )
  ) AS [resource-permissions],
  -- Misc permissions
  JSON_QUERY(
    CONCAT(
      '[',
      (
        SELECT
          STRING_AGG(CONVERT(VARCHAR(MAX), p.[offset]), ',')
        FROM
          (
            SELECT DISTINCT
              mp.[offset]
            FROM
              hg_system.users_security_roles AS usr
              INNER JOIN hg_system.misc_permission_grants AS mpg ON mpg.security_role_id = usr.security_role_id
              INNER JOIN hg_system.misc_permissions AS mp ON mp.id = mpg.misc_permission_id
            WHERE
              usr.user_id = u.id
          ) AS p
      ),
      ']'
    )
  ) AS [misc-permissions]
FROM
  hg.users AS u
WHERE
  u.id = @id
FOR JSON
  PATH,
  WITHOUT_ARRAY_WRAPPER;`)
var UsersUpsertPrivileged = NewPrivilegedQuery(`BEGIN TRAN;

BEGIN TRY DECLARE @out
TABLE (
	id NVARCHAR(36),
	oid NVARCHAR(36),
	given_name NVARCHAR(64),
	family_name NVARCHAR(64),
	display_name NVARCHAR(128),
	email_address NVARCHAR(320),
	created_at DATETIMEOFFSET,
	modified_at DATETIMEOFFSET
);

-- Try update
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

-- Insert if not found
IF @@ROWCOUNT = 0 BEGIN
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

END;

-- Return user and effective permissions
SELECT
	JSON_QUERY(
		(
			SELECT
				u.id,
				u.oid,
				u.given_name,
				u.family_name,
				u.display_name,
				u.email_address,
				u.created_at,
				u.modified_at
			FOR JSON
				PATH,
				WITHOUT_ARRAY_WRAPPER
		)
	) AS [user],
	-- Resource permissions
	JSON_QUERY(
		CONCAT(
			'[',
			COALESCE(
				(
					SELECT
						STRING_AGG(CONVERT(VARCHAR(MAX), p.[offset]), ',')
					FROM
						(
							SELECT DISTINCT
								rp.[offset]
							FROM
								hg_system.users_security_roles AS usr
								INNER JOIN hg_system.resource_permission_grants AS rpg ON rpg.security_role_id = usr.security_role_id
								INNER JOIN hg_system.resource_permissions AS rp ON rp.id = rpg.resource_permission_id
							WHERE
								usr.user_id = u.id
						) AS p
				),
				''
			),
			']'
		)
	) AS [resource-permissions],
	-- Misc permissions
	JSON_QUERY(
		CONCAT(
			'[',
			COALESCE(
				(
					SELECT
						STRING_AGG(CONVERT(VARCHAR(MAX), p.[offset]), ',')
					FROM
						(
							SELECT DISTINCT
								mp.[offset]
							FROM
								hg_system.users_security_roles AS usr
								INNER JOIN hg_system.misc_permission_grants AS mpg ON mpg.security_role_id = usr.security_role_id
								INNER JOIN hg_system.misc_permissions AS mp ON mp.id = mpg.misc_permission_id
							WHERE
								usr.user_id = u.id
						) AS p
				),
				''
			),
			']'
		)
	) AS [misc-permissions]
FROM
	@out AS u
FOR JSON
	PATH,
	WITHOUT_ARRAY_WRAPPER;

COMMIT TRAN;

END TRY BEGIN CATCH IF @@TRANCOUNT > 0 ROLLBACK TRAN;

THROW;

END CATCH;
`)
