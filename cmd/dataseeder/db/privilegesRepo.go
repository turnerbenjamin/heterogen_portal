package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"uuid"

	mssql "github.com/microsoft/go-mssqldb"
)

type PrivilegesRepo struct {
	db *sql.DB
}

func (r *PrivilegesRepo) UpsertSystemAdminRole(
	ctx context.Context,
	displayName string,
	seedUserId uuid.UUID,
) (uuid.UUID, error) {
	q := `
BEGIN TRY
    BEGIN TRAN;

    DECLARE @out TABLE (
        id UNIQUEIDENTIFIER
    );

    DECLARE @role_id UNIQUEIDENTIFIER;

    -- Try update
    UPDATE hg_system.security_roles
    SET
        modified_at = SYSUTCDATETIME(),
        modified_by_id = @seedUser
    OUTPUT inserted.id INTO @out
    WHERE display_name = @displayName;

    -- Insert if not found
    IF @@ROWCOUNT = 0
    BEGIN
        INSERT INTO hg_system.security_roles (
            display_name,
            is_system,
            created_at,
            created_by_id,
            modified_at,
            modified_by_id
        )
        OUTPUT inserted.id INTO @out
        VALUES (
            @displayName,
            @isSystem,
            SYSUTCDATETIME(),
            @seedUser,
            SYSUTCDATETIME(),
            @seedUser
        );
    END;

    SELECT TOP (1) @role_id = id FROM @out;

    -- Grant all resource permissions
    INSERT INTO hg_system.resource_permission_grants (
        security_role_id,
        resource_permission_id,
        granted_by_id
    )
    SELECT
        @role_id,
        p.id,
        @seedUser
    FROM hg_system.resource_permissions AS p
		WHERE p.scope = 1
    AND NOT EXISTS (
        SELECT 1
        FROM hg_system.resource_permission_grants AS g
        WHERE g.security_role_id = @role_id
          AND g.resource_permission_id = p.id
    );

		-- Grant all misc permissions
		INSERT INTO hg_system.misc_permission_grants (
				security_role_id,
				misc_permission_id,
                granted_by_id
		)
		SELECT
				@role_id,
				p.id,
                @seedUser
		FROM hg_system.misc_permissions AS p
		WHERE NOT EXISTS (
				SELECT 1
				FROM hg_system.misc_permission_grants AS g
				WHERE g.security_role_id = @role_id
					AND g.misc_permission_id = p.id
		);

		-- Grant seed user the role if not already assigned
		IF NOT EXISTS (
				SELECT 1
				FROM hg_system.users_security_roles
				WHERE user_id = @seedUser
					AND security_role_id = @role_id
		)
		BEGIN
				INSERT INTO hg_system.users_security_roles (
						user_id,
						security_role_id,
                        granted_by_id
				)
				VALUES (
						@seedUser,
						@role_id,
                        @seedUser
				);
		END;

    COMMIT TRAN;

    SELECT @role_id AS id;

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
		sql.Named("displayName", displayName),
		sql.Named("seedUser", seedUserId),
		sql.Named("isSystem", true),
	)

	var id mssql.UniqueIdentifier
	err := row.Scan(&id)
	return uuid.UUID(id), err
}

func (r *PrivilegesRepo) UpsertPortalAdminRole(
	ctx context.Context,
	displayName string,
	seedUserId uuid.UUID,
	testUserId uuid.UUID,
) (uuid.UUID, error) {
	q := `
BEGIN TRY
    BEGIN TRAN;

    DECLARE @out TABLE (
        id UNIQUEIDENTIFIER
    );

    DECLARE @role_id UNIQUEIDENTIFIER;

    -- Try update
    UPDATE hg_system.security_roles
    SET
        modified_at = SYSUTCDATETIME(),
        modified_by_id = @seedUser
    OUTPUT inserted.id INTO @out
    WHERE display_name = @displayName;

    -- Insert if not found
    IF @@ROWCOUNT = 0
    BEGIN
        INSERT INTO hg_system.security_roles (
            display_name,
            is_system,
            created_at,
            created_by_id,
            modified_at,
            modified_by_id
        )
        OUTPUT inserted.id INTO @out
        VALUES (
            @displayName,
            @isSystem,
            SYSUTCDATETIME(),
            @seedUser,
            SYSUTCDATETIME(),
            @seedUser
        );
    END;

    SELECT TOP (1) @role_id = id FROM @out;

    -- Grant all resource permissions
    INSERT INTO hg_system.resource_permission_grants (
        security_role_id,
        resource_permission_id,
        granted_by_id
    )
    SELECT
        @role_id,
        p.id,
        @seedUser
    FROM hg_system.resource_permissions AS p
		WHERE p.scope = 1
    AND NOT EXISTS (
        SELECT 1
        FROM hg_system.resource_permission_grants AS g
        WHERE g.security_role_id = @role_id
          AND g.resource_permission_id = p.id
    );

		-- Grant test user the role if not already assigned
		IF NOT EXISTS (
				SELECT 1
				FROM hg_system.users_security_roles
				WHERE user_id = @testUser
					AND security_role_id = @role_id
		)
		BEGIN
				INSERT INTO hg_system.users_security_roles (
						user_id,
						security_role_id,
                        granted_by_id
				)
				VALUES (
						@testUser,
						@role_id,
                        @seedUser
				);
		END;

    COMMIT TRAN;

    SELECT @role_id AS id;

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
		sql.Named("displayName", displayName),
		sql.Named("seedUser", seedUserId),
		sql.Named("testUser", testUserId),
		sql.Named("isSystem", false),
	)

	var id mssql.UniqueIdentifier
	err := row.Scan(&id)
	return uuid.UUID(id), err
}

func (r *PrivilegesRepo) UpsertAppUserRole(
	ctx context.Context,
	displayName string,
	recordResources []string,
	globalResources []string,
	seedUserId uuid.UUID,
	testUserId uuid.UUID,
) (uuid.UUID, error) {
	q := `
BEGIN TRY
    BEGIN TRAN;

    DECLARE @out TABLE (
        id UNIQUEIDENTIFIER
    );

    DECLARE @role_id UNIQUEIDENTIFIER;

    DECLARE @record_resources TABLE (
        table_name NVARCHAR(50) PRIMARY KEY
    );

    DECLARE @global_resources TABLE (
        table_name NVARCHAR(50) PRIMARY KEY
    );

    -- Parse resource names
    INSERT INTO @record_resources (table_name)
    SELECT value
    FROM OPENJSON(@recordResources);

    INSERT INTO @global_resources (table_name)
    SELECT value
    FROM OPENJSON(@globalResources);

    -- Upsert role
    UPDATE hg_system.security_roles
    SET
        modified_at = SYSUTCDATETIME(),
        modified_by_id = @seedUser
    OUTPUT inserted.id INTO @out
    WHERE display_name = @displayName;

    IF @@ROWCOUNT = 0
    BEGIN
        INSERT INTO hg_system.security_roles (
            display_name,
            is_system,
            created_at,
            created_by_id,
            modified_at,
            modified_by_id
        )
        OUTPUT inserted.id INTO @out
        VALUES (
            @displayName,
            @isSystem,
            SYSUTCDATETIME(),
            @seedUser,
            SYSUTCDATETIME(),
            @seedUser
        );
    END;

    SELECT TOP (1) @role_id = id
    FROM @out;

    -- Grant record-scoped permissions
    INSERT INTO hg_system.resource_permission_grants (
        security_role_id,
        resource_permission_id,
        granted_by_id
    )
    SELECT
        @role_id,
        p.id,
        @seedUser
    FROM hg_system.resource_permissions AS p
    INNER JOIN hg_system.resources AS res
        ON res.id = p.resource_id
    INNER JOIN @record_resources AS r
        ON r.table_name = res.table_name
    WHERE p.scope = 2
      AND (p.verb = 1 OR p.verb = 3)
      AND NOT EXISTS (
          SELECT 1
          FROM hg_system.resource_permission_grants AS g
          WHERE g.security_role_id = @role_id
            AND g.resource_permission_id = p.id
      );

    -- Grant global-scoped permissions
    INSERT INTO hg_system.resource_permission_grants (
        security_role_id,
        resource_permission_id
    )
    SELECT
        @role_id,
        p.id
    FROM hg_system.resource_permissions AS p
    INNER JOIN hg_system.resources AS res
        ON res.id = p.resource_id
    INNER JOIN @global_resources AS r
        ON r.table_name = res.table_name
    WHERE p.scope = 1
      AND (p.verb = 1 OR p.verb = 3)
      AND NOT EXISTS (
          SELECT 1
          FROM hg_system.resource_permission_grants AS g
          WHERE g.security_role_id = @role_id
            AND g.resource_permission_id = p.id
      );

    -- Grant test user the role if not already assigned
    IF NOT EXISTS (
        SELECT 1
        FROM hg_system.users_security_roles
        WHERE user_id = @testUser
          AND security_role_id = @role_id
    )
    BEGIN
        INSERT INTO hg_system.users_security_roles (
            user_id,
            security_role_id,
            granted_by_id
        )
        VALUES (
            @testUser,
            @role_id,
            @seedUser
        );
    END;

    COMMIT TRAN;

    SELECT @role_id AS id;

END TRY
BEGIN CATCH
    IF @@TRANCOUNT > 0
        ROLLBACK TRAN;

    THROW;
END CATCH;
	`

	recordJSON, err := json.Marshal(recordResources)
	if err != nil {
		return uuid.Nil(), err
	}

	globalJSON, err := json.Marshal(globalResources)
	if err != nil {
		return uuid.Nil(), err
	}

	row := r.db.QueryRowContext(
		ctx,
		q,
		sql.Named("displayName", displayName),
		sql.Named("seedUser", seedUserId),
		sql.Named("testUser", testUserId),
		sql.Named("recordResources", string(recordJSON)),
		sql.Named("globalResources", string(globalJSON)),
		sql.Named("isSystem", false),
	)

	var id mssql.UniqueIdentifier

	err = row.Scan(&id)
	return uuid.UUID(id), err
}
