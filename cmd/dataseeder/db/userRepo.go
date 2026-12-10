package db

import (
	"context"
	"database/sql"
	"uuid"

	mssql "github.com/microsoft/go-mssqldb"
)

type UserRepo struct {
	db *sql.DB
}

func (r *UserRepo) UpsertUser(
	ctx context.Context,
	oid uuid.UUID,
	givenName string,
	familyName string,
	displayName string,
	emailAddress string,
) (uuid.UUID, error) {
	q := `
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
			@oid, 
			@givenName, 
			@familyName, 
			@displayName, 
			@emailAddress, 
			SYSUTCDATETIME(), 
			SYSUTCDATETIME());
		END

		SELECT id FROM @out;

		COMMIT TRAN;
		END TRY
		BEGIN CATCH
			IF @@TRANCOUNT > 0
				ROLLBACK TRAN;
			THROW;
		END CATCH;
	`

	row := r.db.QueryRowContext(
		ctx,
		q,
		sql.Named("oid", oid),
		sql.Named("givenName", givenName),
		sql.Named("familyName", familyName),
		sql.Named("displayName", displayName),
		sql.Named("emailAddress", emailAddress),
	)

	var id mssql.UniqueIdentifier
	err := row.Scan(&id)
	return uuid.UUID(id), err
}

func (r *UserRepo) UpsertAppUser(
	ctx context.Context,
	umiName string,
	roleName string,
) (int, error) {
	q := `
        SET XACT_ABORT ON;

        BEGIN TRY
            BEGIN TRAN;

            DECLARE @SQL nvarchar(max);
            DECLARE @PrincipalId int;

            -- Ensure the role exists
            IF NOT EXISTS (
                SELECT 1
                FROM sys.database_principals
                WHERE name = @RoleName
                  AND type = 'R'
            )
                THROW 50002, 'Database role does not exist', 1;

            -- Find existing external user
            SELECT @PrincipalId = principal_id
            FROM sys.database_principals
            WHERE name = @UmiName
              AND type = 'E';

            -- Create user if necessary
            IF @PrincipalId IS NULL
            BEGIN
                SET @SQL =
                    N'CREATE USER ' + QUOTENAME(@UmiName) +
                    N' FROM EXTERNAL PROVIDER;';

                EXEC sp_executesql @SQL;

                SELECT @PrincipalId = principal_id
                FROM sys.database_principals
                WHERE name = @UmiName
                  AND type = 'E';
            END;

            IF @PrincipalId IS NULL
                THROW 50003, 'Failed to create or find database user', 1;

            -- Add role membership if necessary
            IF NOT EXISTS (
                SELECT 1
                FROM sys.database_role_members rm
                WHERE rm.role_principal_id = (
                    SELECT principal_id
                    FROM sys.database_principals
                    WHERE name = @RoleName
                      AND type = 'R'
                )
                AND rm.member_principal_id = @PrincipalId
            )
            BEGIN
                SET @SQL =
                    N'ALTER ROLE ' + QUOTENAME(@RoleName) +
                    N' ADD MEMBER ' + QUOTENAME(@UmiName) + N';';

                EXEC sp_executesql @SQL;
            END;

            COMMIT TRAN;

            SELECT @PrincipalId;

        END TRY
        BEGIN CATCH
            IF @@TRANCOUNT > 0
                ROLLBACK TRAN;

            THROW;
        END CATCH;
    `

	var principalID int

	err := r.db.QueryRowContext(
		ctx,
		q,
		sql.Named("RoleName", roleName),
		sql.Named("UmiName", umiName),
	).Scan(&principalID)

	if err != nil {
		return 0, err
	}

	return principalID, nil
}
