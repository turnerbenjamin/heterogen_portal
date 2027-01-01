-- +goose Up
-- +goose StatementBegin
--** SCHEMA: INIT SCHEMAS **--
EXEC ('CREATE SCHEMA hg AUTHORIZATION dbo');

EXEC ('CREATE SCHEMA hg_api AUTHORIZATION dbo');

EXEC ('CREATE SCHEMA hg_system AUTHORIZATION dbo');

EXEC ('CREATE SCHEMA hg_enum AUTHORIZATION dbo');

-- +goose StatementEnd
--** PROC: DROP SCHEMA PROCEDURE **--
-- +goose StatementBegin
CREATE OR ALTER PROCEDURE hg_system.drop_schema_with_objects @schema_name SYSNAME AS BEGIN
SET
NOCOUNT ON;

DECLARE @schema_id INT = SCHEMA_ID(@schema_name);

IF @schema_id IS NULL RETURN;

DECLARE @sql NVARCHAR(MAX) = N'',
@pass INT = 0,
@remaining INT = 1;

-- Security policies first
SELECT
    @sql += N'DROP SECURITY POLICY ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(name) + N';'
FROM
    sys.security_policies
WHERE
    schema_id = @schema_id;

IF @sql <> N'' EXEC sys.sp_executesql @sql;

-- Foreign keys on tables in this schema
SET
    @sql = N'';

SELECT
    @sql += N'ALTER TABLE ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(OBJECT_NAME(parent_object_id)) + N' DROP CONSTRAINT ' + QUOTENAME(name) + N';'
FROM
    sys.foreign_keys
WHERE
    SCHEMA_ID(OBJECT_SCHEMA_NAME(parent_object_id)) = @schema_id;

IF @sql <> N'' EXEC sys.sp_executesql @sql;

-- Everything else, retrying so schema-bound dependencies resolve
WHILE @remaining > 0
AND @pass < 10 BEGIN
SET
    @pass += 1;

DECLARE @drop NVARCHAR(MAX);

DECLARE c CURSOR LOCAL FAST_FORWARD FOR
SELECT
    N'DROP ' + CASE o.type
        WHEN 'P' THEN N'PROCEDURE'
        WHEN 'V' THEN N'VIEW'
        WHEN 'U' THEN N'TABLE'
        WHEN 'SN' THEN N'SYNONYM'
        ELSE N'FUNCTION'
    END + N' ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(o.name) + N';'
FROM
    sys.objects AS o
WHERE
    o.schema_id = @schema_id
    AND o.type IN ('P', 'V', 'FN', 'IF', 'TF', 'U', 'SN')
ORDER BY
    CASE o.type
        WHEN 'P' THEN 1
        WHEN 'V' THEN 2
        WHEN 'U' THEN 4
        ELSE 3
    END;

OPEN c;

FETCH NEXT
FROM
    c
INTO
    @drop;

WHILE @@FETCH_STATUS = 0 BEGIN BEGIN TRY EXEC sys.sp_executesql @drop;

END TRY BEGIN CATCH END CATCH;

FETCH NEXT
FROM
    c
INTO
    @drop;

END;

CLOSE c;

DEALLOCATE c;

SELECT
    @remaining = COUNT(*)
FROM
    sys.objects
WHERE
    schema_id = @schema_id
    AND
type IN ('P', 'V', 'FN', 'IF', 'TF', 'U', 'SN');

END;

IF @remaining > 0 THROW 50500,
'Could not drop all objects in schema',
1;

SET
    @sql = N'DROP SCHEMA IF EXISTS ' + QUOTENAME(@schema_name) + N';';

EXEC sys.sp_executesql @sql;

END;

-- +goose StatementEnd
-- +goose StatementBegin
--** PROC: REMOVE RESOURCE **--
CREATE OR ALTER PROCEDURE hg_system.remove_resource @resource_id UNIQUEIDENTIFIER AS BEGIN
SET
NOCOUNT ON;

SET
XACT_ABORT ON;

BEGIN TRAN;

DELETE g
FROM
    hg_system.resource_permission_grants AS g
    JOIN hg_system.resource_permissions AS p ON p.id = g.resource_permission_id
WHERE
    p.resource_id = @resource_id;

DELETE hg_system.resource_permissions
WHERE
    resource_id = @resource_id;

DELETE hg_system.agency
WHERE
    resource_id = @resource_id;

DELETE hg_system.resource_columns
WHERE
    resource_id = @resource_id;

DELETE hg_system.resources
WHERE
    id = @resource_id;

COMMIT;

END;

-- +goose StatementEnd
-- +goose StatementBegin
--** PROC: DROP ROLE PROCEDURE **--
CREATE OR ALTER PROCEDURE hg_system.drop_role_with_members @role_name SYSNAME AS BEGIN
SET
NOCOUNT ON;

DECLARE @sql NVARCHAR(MAX) = N'';

SELECT
    @sql += N'ALTER ROLE ' + QUOTENAME(r.name) + N' DROP MEMBER ' + QUOTENAME(m.name) + N';'
FROM
    sys.database_role_members AS rm
    JOIN sys.database_principals AS r ON r.principal_id = rm.role_principal_id
    JOIN sys.database_principals AS m ON m.principal_id = rm.member_principal_id
WHERE
    r.name = @role_name
    AND r.type = 'R';

IF @sql <> N'' EXEC sys.sp_executesql @sql;

SET
    @sql = N'DROP ROLE IF EXISTS ' + QUOTENAME(@role_name) + N';';

EXEC sys.sp_executesql @sql;

END;

-- +goose StatementEnd
-- +goose StatementBegin
--** ENUM: RESOURCE PERMISSIONS SCOPE **--
CREATE TABLE hg_enum.resource_permissions_scope (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,
    CONSTRAINT PK_hg_enum_resource_permissions_scope PRIMARY KEY (enum_value),
    CONSTRAINT UQ_hg_enum_resource_permissions_scope UNIQUE (display_name)
);

DECLARE @resource_permissions_scope_global TINYINT = 1 DECLARE @resource_permissions_scope_record TINYINT = 2
INSERT INTO
    hg_enum.resource_permissions_scope (enum_value, display_name)
VALUES
    (@resource_permissions_scope_global, N'Global'),
    (@resource_permissions_scope_record, N'Record');

--** ENUM: RESOURCE PERMISSIONS VERB **--
CREATE TABLE hg_enum.resource_permissions_verb (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,
    CONSTRAINT PK_hg_enum_resource_permissions_verb PRIMARY KEY (enum_value),
    CONSTRAINT UQ_hg_enum_resource_permissions_verb_display_name UNIQUE (display_name)
);

INSERT INTO
    hg_enum.resource_permissions_verb (enum_value, display_name)
VALUES
    (1, N'Read'),
    (2, N'Create'),
    (3, N'Update'),
    (4, N'Delete');

--** ENUM: RESOURCE TYPE **--
CREATE TABLE hg_enum.resource_table_type (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,
    CONSTRAINT PK_hg_enum_resource_table_type PRIMARY KEY (enum_value),
    CONSTRAINT UQ_hg_enum_resource_table_type UNIQUE (display_name)
);

INSERT INTO
    hg_enum.resource_table_type (enum_value, display_name)
VALUES
    (1, N'Entity'),
    (2, N'Intersect');

--** SYSTEM TABLE: RESOURCES **--
CREATE TABLE hg_system.resources (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    schema_name NVARCHAR(50) NOT NULL,
    table_name NVARCHAR(50) NOT NULL,
    table_type TINYINT NOT NULL,
    display_name NVARCHAR(50) NOT NULL,
    plural_name NVARCHAR(50) NOT NULL,
    primary_column_name NVARCHAR(256),
    agency_resource_id UNIQUEIDENTIFIER NULL REFERENCES hg_system.resources (id),
    agency_column_name SYSNAME NULL,
    CONSTRAINT UQ_resources_table UNIQUE (schema_name, table_name),
    CONSTRAINT FK_resources_table_type FOREIGN KEY (table_type) REFERENCES hg_enum.resource_table_type (enum_value),
    CONSTRAINT CK_resources_agency CHECK (
        (
            agency_resource_id IS NULL
            AND agency_column_name IS NULL
        )
        OR (
            agency_resource_id IS NOT NULL
            AND agency_column_name IS NOT NULL
        )
    ),
    CONSTRAINT CK_primary_column_name CHECK (
        (
            primary_column_name IS NULL
            AND agency_resource_id IS NULL
            AND agency_column_name IS NULL
            AND table_type = 2
        )
        OR (
            primary_column_name IS NOT NULL
            AND table_type = 1
        )
    )
)
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000001',
        N'hg_system',
        N'resources',
        1, -- table
        N'Resource',
        N'Resources',
        'display_name'
    );

--** SYSTEM TABLE: RESOURCE COLUMNS **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000002',
        N'hg_system',
        N'resource_columns',
        1, -- table
        N'Resource Column',
        N'Resource Columns',
        'display_name'
    );

CREATE TABLE hg_system.resource_columns (
    resource_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.resources (id),
    column_name SYSNAME NOT NULL,
    display_name NVARCHAR(128) NOT NULL,
    CONSTRAINT PK_resource_columns PRIMARY KEY (resource_id, column_name)
);

--** ENTITY: USERS **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000003',
        N'hg',
        N'users',
        1, -- table
        N'User',
        N'Users',
        'display_name'
    );

CREATE TABLE hg.users (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    oid UNIQUEIDENTIFIER NOT NULL CONSTRAINT UQ_users_oid UNIQUE,
    display_name NVARCHAR(128) NOT NULL CONSTRAINT UQ_users_display_name UNIQUE CONSTRAINT CK_users_display_name CHECK (LEN(display_name) > 0),
    given_name NVARCHAR(64) NOT NULL CHECK (LEN(given_name) > 0),
    family_name NVARCHAR(64) NOT NULL CHECK (LEN(family_name) > 0),
    email_address NVARCHAR(320) NOT NULL CHECK (LEN(email_address) > 0),
    created_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_users_created_at DEFAULT SYSUTCDATETIME(),
    created_by_id UNIQUEIDENTIFIER NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_users_modified_at DEFAULT SYSUTCDATETIME(),
    modified_by_id UNIQUEIDENTIFIER NULL,
    CONSTRAINT FK_users_created_by_id FOREIGN KEY (created_by_id) REFERENCES hg.users (id),
    CONSTRAINT FK_users_modified_by_id FOREIGN KEY (modified_by_id) REFERENCES hg.users (id)
);

-- +goose StatementEnd
--** SYSTEM TABLE: SECURITY ROLES **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000004',
        N'hg_system',
        N'security_roles',
        1, -- table
        N'Security Role',
        N'Security Roles',
        'display_name'
    );

-- +goose StatementBegin
CREATE TABLE hg_system.security_roles (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0),
    is_system BIT NOT NULL,
    created_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_security_roles_created_at DEFAULT SYSUTCDATETIME(),
    created_by_id UNIQUEIDENTIFIER NOT NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_security_roles_modified_at DEFAULT SYSUTCDATETIME(),
    modified_by_id UNIQUEIDENTIFIER NOT NULL,
    CONSTRAINT FK_security_roles_created_by FOREIGN KEY (created_by_id) REFERENCES hg.users (id),
    CONSTRAINT FK_security_roles_modified_by FOREIGN KEY (modified_by_id) REFERENCES hg.users (id)
);

CREATE UNIQUE INDEX UX_security_roles_system ON hg_system.security_roles (is_system)
WHERE
    is_system = 1;

-- +goose StatementEnd
--** INTERSECT: USERS::SECURITY ROLES [USER SECURITY ROLE GRANTS] **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000005',
        N'hg_system',
        N'users_security_roles',
        2, -- intersect
        N'User Security Role Assignment',
        N'User Security Role Assignments'
    );

-- +goose StatementBegin
CREATE TABLE hg_system.users_security_roles (
    user_id UNIQUEIDENTIFIER NOT NULL,
    security_role_id UNIQUEIDENTIFIER NOT NULL,
    granted_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_users_security_roles_granted_at DEFAULT SYSUTCDATETIME(),
    granted_by_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg.users (id),
    CONSTRAINT PK_users_security_roles PRIMARY KEY (user_id, security_role_id),
    CONSTRAINT FK_users_security_roles_user FOREIGN KEY (user_id) REFERENCES hg.users (id),
    CONSTRAINT FK_users_security_roles_security_role FOREIGN KEY (security_role_id) REFERENCES hg_system.security_roles (id)
);

CREATE INDEX IX_users_security_roles_security_role_id ON hg_system.users_security_roles (security_role_id, user_id);

-- +goose StatementEnd
--** SYSTEM TABLE: USER RECORD AGENCY**--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000006',
        N'hg_system',
        N'agency',
        2, -- intersect
        N'User Agency Record',
        N'User Agency Records'
    );

-- +goose StatementBegin
CREATE TABLE hg_system.agency (
    user_id UNIQUEIDENTIFIER NOT NULL,
    resource_id UNIQUEIDENTIFIER NOT NULL,
    record_id UNIQUEIDENTIFIER NOT NULL,
    CONSTRAINT PK_agency PRIMARY KEY (user_id, resource_id, record_id),
    CONSTRAINT FK_agency_user FOREIGN KEY (user_id) REFERENCES hg.users (id),
    CONSTRAINT FK_agency_resource FOREIGN KEY (resource_id) REFERENCES hg_system.resources (id)
);

CREATE INDEX IX_agency_resource_record ON hg_system.agency (resource_id, record_id);

-- +goose StatementEnd
--** SYSTEM TABLE: RESOURCE PERMISSIONS **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000007',
        N'hg_system',
        N'resource_permissions',
        1, -- table
        N'Resource Permission',
        N'Resource Permissions',
        'display_name'
    );

-- +goose StatementBegin
CREATE TABLE hg_system.resource_permissions (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    [offset] SMALLINT IDENTITY(0, 1) NOT NULL UNIQUE,
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0),
    resource_id UNIQUEIDENTIFIER NOT NULL,
    verb TINYINT NOT NULL,
    scope TINYINT NOT NULL,
    CONSTRAINT UQ_resource_permissions_definition UNIQUE (resource_id, verb, scope),
    CONSTRAINT FK_resource_permissions_resource FOREIGN KEY (resource_id) REFERENCES hg_system.resources (id),
    CONSTRAINT FK_resource_permissions_verb FOREIGN KEY (verb) REFERENCES hg_enum.resource_permissions_verb (enum_value),
    CONSTRAINT FK_resource_permissions_scope FOREIGN KEY (scope) REFERENCES hg_enum.resource_permissions_scope (enum_value)
);

-- +goose StatementEnd
--** INTERSECT: SECURITY_ROLES::RESOURCE PERMISSIONS [RESOURCE PERMISSION GRANTS] **--
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000008',
        N'hg_system',
        N'resource_permission_grants',
        2, -- intersect
        N'Security Role Permission',
        N'Security Role Permissions'
    );

-- +goose StatementBegin
CREATE TABLE hg_system.resource_permission_grants (
    security_role_id UNIQUEIDENTIFIER NOT NULL,
    resource_permission_id UNIQUEIDENTIFIER NOT NULL,
    granted_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_resource_permission_grants_granted_at DEFAULT SYSUTCDATETIME(),
    granted_by_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg.users (id),
    CONSTRAINT PK_resource_permission_grants PRIMARY KEY (security_role_id, resource_permission_id),
    CONSTRAINT FK_resource_permission_grants_security_role FOREIGN KEY (security_role_id) REFERENCES hg_system.security_roles (id),
    CONSTRAINT FK_resource_permission_grants_resource_permission FOREIGN KEY (resource_permission_id) REFERENCES hg_system.resource_permissions (id)
);

-- +goose StatementEnd
-- +goose StatementBegin
CREATE INDEX IX_resource_permission_grants_role_permission ON hg_system.resource_permission_grants (security_role_id, resource_permission_id);

-- +goose StatementEnd
--** SYSTEM VIEW: USER RESOURCE PERMISSIONS VIEW **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_system.user_resource_permissions
WITH
    SCHEMABINDING AS
SELECT
    usr.user_id,
    p.resource_id,
    p.verb,
    p.scope,
    pg.security_role_id,
    pg.resource_permission_id
FROM
    hg_system.users_security_roles AS usr
    JOIN hg_system.resource_permission_grants AS pg ON pg.security_role_id = usr.security_role_id
    JOIN hg_system.resource_permissions AS p ON p.id = pg.resource_permission_id;

-- +goose StatementEnd
-- +goose StatementBegin
CREATE UNIQUE CLUSTERED INDEX UX_user_resource_permissions ON hg_system.user_resource_permissions (
    user_id,
    resource_id,
    verb,
    scope,
    security_role_id,
    resource_permission_id
);

-- +goose StatementEnd
--** ROLE: APP USER **--
-- +goose StatementBegin
IF NOT EXISTS (
    SELECT
        1
    FROM
        sys.database_principals
    WHERE
        name = N'migration_user'
) CREATE
ROLE migration_user;

IF NOT EXISTS (
    SELECT
        1
    FROM
        sys.database_principals
    WHERE
        name = N'privileged_app_user'
) CREATE
ROLE privileged_app_user;

IF NOT EXISTS (
    SELECT
        1
    FROM
        sys.database_principals
    WHERE
        name = N'standard_app_user'
) CREATE
ROLE standard_app_user;

-- +goose StatementEnd
--** FUNCTION: RESOURCE ACCESS **--
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_resource_access (
    @permission_resource UNIQUEIDENTIFIER, -- resource the permission is defined on (e.g. seed_lots)
    @agency_resource UNIQUEIDENTIFIER, -- resource agency is held over (e.g. businesses); same as above for direct ownership
    @agency_record_id UNIQUEIDENTIFIER, -- the row's own id, or its parent key (e.g. issued_by_id) 
    @verb TINYINT,
    @allow_record_scope BIT
) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN (
        SELECT
            1 AS access_result
        WHERE
            (
                IS_MEMBER('privileged_app_user') = 1
                AND SESSION_CONTEXT(N'UserId') IS NULL
            )
            OR IS_MEMBER('migration_user') = 1
            OR IS_MEMBER('db_owner') = 1
            -- Global grant: no reference to the row
            OR EXISTS (
                SELECT
                    1
                FROM
                    hg_system.user_resource_permissions AS up
                WITH
                    (NOEXPAND)
                WHERE
                    up.user_id = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
                    AND up.resource_id = @permission_resource
                    AND up.verb = @verb
                    AND up.scope = 1
            )
            -- Record grant: role permission (static) + agency over the owning record (per-row seek)
            OR (
                @allow_record_scope = 1
                AND EXISTS (
                    SELECT
                        1
                    FROM
                        hg_system.user_resource_permissions AS up
                    WITH
                        (NOEXPAND)
                    WHERE
                        up.user_id = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
                        AND up.resource_id = @permission_resource
                        AND up.verb = @verb
                        AND up.scope = 2
                )
                AND EXISTS (
                    SELECT
                        1
                    FROM
                        hg_system.agency AS a
                    WHERE
                        a.user_id = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
                        AND a.resource_id = @agency_resource
                        AND a.record_id = @agency_record_id
                )
            )
    );

-- +goose StatementEnd
--** RLS_DEFINITION: USERS **--
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Read Users [Global]',
        '00000000-0000-0000-0000-000000000003',
        1,
        1
    ),
    (
        N'Read Users [Record]',
        '00000000-0000-0000-0000-000000000003',
        1,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_read (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000003',
        '00000000-0000-0000-0000-000000000003',
        @id,
        1,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Create Users [Global]',
        '00000000-0000-0000-0000-000000000003',
        2,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_create (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000003',
        '00000000-0000-0000-0000-000000000003',
        @id,
        2,
        0
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Update Users [Global]',
        '00000000-0000-0000-0000-000000000003',
        3,
        1
    ),
    (
        N'Update Users [Record]',
        '00000000-0000-0000-0000-000000000003',
        3,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_update (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000003',
        '00000000-0000-0000-0000-000000000003',
        @id,
        3,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Delete Users [Global]',
        '00000000-0000-0000-0000-000000000003',
        4,
        1
    ),
    (
        N'Delete Users [Record]',
        '00000000-0000-0000-0000-000000000003',
        4,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_delete (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000003',
        '00000000-0000-0000-0000-000000000003',
        @id,
        4,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE
SECURITY POLICY hg.users_policy
ADD BLOCK PREDICATE hg.fn_users_create (id) ON hg.users AFTER
INSERT
,
ADD BLOCK PREDICATE hg.fn_users_update (id) ON hg.users BEFORE
UPDATE,
ADD BLOCK PREDICATE hg.fn_users_update (id) ON hg.users AFTER
UPDATE,
ADD BLOCK PREDICATE hg.fn_users_delete (id) ON hg.users BEFORE
DELETE
WITH
    (STATE = ON);

-- +goose StatementEnd
--** APP VIEW: USERS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.users AS
SELECT
    u.id,
    u.display_name,
    u.created_at,
    u.created_by_id,
    u.modified_at,
    u.modified_by_id
FROM
    hg.users AS u;

-- +goose StatementEnd
--** APP VIEW: USERS (PROTECTED) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.users_protected AS
SELECT
    u.id,
    u.display_name,
    u.created_at,
    u.created_by_id,
    u.modified_at,
    u.modified_by_id,
    u.oid,
    u.given_name,
    u.family_name,
    u.email_address
FROM
    hg.users AS u
    CROSS APPLY hg.fn_users_read (u.id) AS a;

-- +goose StatementEnd
--** SYSTEM TABLE: MISC PERMISSIONS **--
-- +goose StatementBegin
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000009',
        N'hg_system',
        N'misc_permissions',
        1, -- table
        N'Misc Permission',
        N'Misc Permissions',
        'display_name'
    );

CREATE TABLE hg_system.misc_permissions (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY,
    [offset] SMALLINT IDENTITY(0, 1) NOT NULL UNIQUE,
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0)
);

-- +goose StatementEnd
--** INTERSECT: SECURITY_ROLES::MISC PERMISSIONS [MISC PERMISSION GRANTS] **--
-- +goose StatementBegin
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000010',
        N'hg_system',
        N'misc_permission_grants',
        2, -- intersect
        N'Security Role Misc Permission',
        N'Security Role Misc Permissions'
    );

CREATE TABLE hg_system.misc_permission_grants (
    security_role_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.security_roles (id),
    misc_permission_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.misc_permissions (id),
    granted_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_misc_permission_grants_granted_at DEFAULT SYSUTCDATETIME(),
    granted_by_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg.users (id),
    CONSTRAINT PK_misc_permission_grants PRIMARY KEY (security_role_id, misc_permission_id)
);

-- +goose StatementEnd
-- +goose StatementBegin
CREATE INDEX IX_misc_permission_grants_role_permission ON hg_system.misc_permission_grants (security_role_id, misc_permission_id);

-- +goose StatementEnd
--** SYSTEM VIEW: USER MISC PERMISSIONS VIEW **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_system.user_misc_permissions
WITH
    SCHEMABINDING AS
SELECT
    usr.user_id,
    g.misc_permission_id,
    g.security_role_id
FROM
    hg_system.users_security_roles AS usr
    JOIN hg_system.misc_permission_grants AS g ON g.security_role_id = usr.security_role_id;

-- +goose StatementEnd
-- +goose StatementBegin
CREATE UNIQUE CLUSTERED INDEX UX_user_misc_permissions ON hg_system.user_misc_permissions (user_id, misc_permission_id, security_role_id);

-- +goose StatementEnd
--** MISC PERMISSION PROCEDURE: ASSIGN SECURITY ROLE **--
-- +goose StatementBegin
INSERT
    hg_system.misc_permissions (id, display_name)
VALUES
    (
        '00000000-0000-0000-0001-000000000001',
        N'Assign Security Role'
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER PROCEDURE hg_api.assign_security_role @user_id UNIQUEIDENTIFIER,
@security_role_id UNIQUEIDENTIFIER AS BEGIN
SET
NOCOUNT ON;

SET
XACT_ABORT ON;

DECLARE @actor_id UNIQUEIDENTIFIER = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'));

IF @actor_id IS NULL THROW 50401,
'Not authenticated',
1;

DECLARE @permission UNIQUEIDENTIFIER = '00000000-0000-0000-0001-000000000001';

-- assign_security_role
IF NOT EXISTS (
    SELECT
        1
    FROM
        hg_system.user_misc_permissions
    WITH
        (NOEXPAND)
    WHERE
        user_id = @actor_id
        AND misc_permission_id = @permission
) THROW 50403,
'Not permitted',
1;

IF NOT EXISTS (
    SELECT
        1
    FROM
        hg.users
    WHERE
        id = @user_id
) THROW 50404,
'User not found',
1;

IF NOT EXISTS (
    SELECT
        1
    FROM
        hg_system.security_roles
    WHERE
        id = @security_role_id
) THROW 50404,
'Security role not found',
1;

-- You cannot grant a role you do not hold
IF NOT EXISTS (
    SELECT
        1
    FROM
        hg_system.users_security_roles
    WHERE
        user_id = @actor_id
        AND security_role_id = @security_role_id
) THROW 50403,
'Cannot assign a role you do not hold',
1;

INSERT
    hg_system.users_security_roles (user_id, security_role_id, granted_by_id)
SELECT
    @user_id,
    @security_role_id,
    @actor_id
WHERE
    NOT EXISTS (
        SELECT
            1
        FROM
            hg_system.users_security_roles
        WITH
            (UPDLOCK, HOLDLOCK)
        WHERE
            user_id = @user_id
            AND security_role_id = @security_role_id
    );

END;

-- +goose StatementEnd
--** APP USER DB PRIVILEGES **--
-- +goose StatementBegin
GRANT
SELECT
,
INSERT
,
UPDATE,
DELETE ON
SCHEMA::hg TO standard_app_user,
privileged_app_user;

GRANT
SELECT
,
    EXECUTE ON
SCHEMA::hg_api TO standard_app_user,
privileged_app_user;

DENY CONTROL ON
SCHEMA::hg_system TO standard_app_user,
privileged_app_user;

DENY CONTROL ON
SCHEMA::hg_enum TO standard_app_user,
privileged_app_user;

-- protected columns - standard app user only as privileged app user bypasses
-- rls
DENY
SELECT
    ON hg.users (oid, given_name, family_name, email_address) TO standard_app_user;

--** MIGRATION USER DB PRIVILEGES **--
GRANT CONTROL ON
SCHEMA::hg TO migration_user;

GRANT CONTROL ON
SCHEMA::hg_api TO migration_user;

GRANT CONTROL ON
SCHEMA::hg_system TO migration_user;

GRANT CONTROL ON
SCHEMA::hg_enum TO migration_user;

GRANT CREATE
SCHEMA,
CREATE
ROLE,
ALTER ANY
ROLE,
ALTER ANY
SECURITY POLICY,
CREATE TABLE,
CREATE VIEW,
CREATE PROCEDURE,
CREATE FUNCTION TO migration_user;

GRANT ALTER ANY
SCHEMA TO migration_user;

-- CREATE SCHEMA ... AUTHORIZATION dbo
GRANT IMPERSONATE ON
USER::dbo TO migration_user;

-- +goose StatementEnd
--** APP VIEW: RESOURCES (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.resources AS
SELECT
    u.id,
    u.display_name
FROM
    hg_system.resources AS u;

-- +goose StatementEnd
--** APP VIEW: SECURITY ROLES (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.security_roles AS
SELECT
    sr.id,
    sr.display_name,
    sr.created_at,
    sr.created_by_id,
    sr.modified_at,
    sr.modified_by_id
FROM
    hg_system.security_roles AS sr;

-- +goose StatementEnd
--** APP VIEW: RESOURCE PERMISSIONS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.resource_permissions AS
SELECT
    rp.id,
    rp.display_name,
    rp.resource_id,
    rp.verb,
    rp.scope
FROM
    hg_system.resource_permissions AS rp;

-- +goose StatementEnd
--** APP VIEW: MISC PERMISSIONS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.misc_permissions AS
SELECT
    mp.id,
    mp.display_name
FROM
    hg_system.misc_permissions AS mp;

-- +goose StatementEnd
--** APP VIEW: RESOURCE PERMISSION GRANTS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.resource_permission_grants AS
SELECT
    rpg.security_role_id,
    rpg.resource_permission_id,
    rpg.granted_at,
    rpg.granted_by_id
FROM
    hg_system.resource_permission_grants AS rpg;

-- +goose StatementEnd
--** APP VIEW: MISC PERMISSION GRANTS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.misc_permission_grants AS
SELECT
    mpg.security_role_id,
    mpg.misc_permission_id,
    mpg.granted_at,
    mpg.granted_by_id
FROM
    hg_system.misc_permission_grants AS mpg;

-- +goose StatementEnd
-- +goose Down
-- ** DROP: SECURITY POLICIES **--
DROP
SECURITY POLICY IF EXISTS hg.users_policy;

DROP FUNCTION IF EXISTS hg.fn_users_delete;

DROP FUNCTION IF EXISTS hg.fn_users_update;

DROP FUNCTION IF EXISTS hg.fn_users_create;

DROP FUNCTION IF EXISTS hg.fn_users_read;

-- ** DROP: SECURITY FUNCTIONS **--
DROP FUNCTION IF EXISTS hg.fn_resource_access;

DROP FUNCTION IF EXISTS hg.fn_has_misc_permission;

-- ** DROP: MISC PROCEDURES ** --
DROP PROCEDURE IF EXISTS hg_api.assign_security_role;

-- ** DROP: VIEWS **--
DROP VIEW IF EXISTS hg_api.users;

DROP VIEW IF EXISTS hg_api.users_protected;

DROP VIEW IF EXISTS hg_system.user_resource_permissions;

DROP VIEW IF EXISTS hg_system.user_misc_permissions;

DROP VIEW IF EXISTS hg_api.resources;

DROP VIEW IF EXISTS hg_api.security_roles;

DROP VIEW IF EXISTS hg_api.resource_permissions;

DROP VIEW IF EXISTS hg_api.misc_permissions;

DROP VIEW IF EXISTS hg_api.resource_permission_grants;

DROP VIEW IF EXISTS hg_api.misc_permission_grants;

-- ** DROP:  TABLES **--
DROP TABLE IF EXISTS hg_system.resource_permission_grants;

DROP TABLE IF EXISTS hg_system.resource_permissions;

DROP TABLE IF EXISTS hg_system.users_security_roles;

DROP TABLE IF EXISTS hg_system.misc_permission_grants;

DROP TABLE IF EXISTS hg_system.misc_permissions;

DROP TABLE IF EXISTS hg_system.security_roles;

DROP TABLE IF EXISTS hg_system.agency;

DROP TABLE IF EXISTS hg.users;

DROP TABLE IF EXISTS hg_system.resource_columns;

DROP TABLE IF EXISTS hg_system.resources;

-- ** DROP: ENUMS **--
DROP TABLE IF EXISTS hg_enum.resource_permissions_scope;

DROP TABLE IF EXISTS hg_enum.resource_permissions_verb;

DROP TABLE IF EXISTS hg_enum.resource_table_type;

-- ** DROP: ROLES **--
EXEC hg_system.drop_role_with_members N'standard_app_user';

EXEC hg_system.drop_role_with_members N'privileged_app_user';

EXEC hg_system.drop_role_with_members N'migration_user';

DROP PROCEDURE IF EXISTS hg_system.drop_role_with_members;

-- ** DROP: SCHEMAS **--
EXEC hg_system.drop_schema_with_objects N'hg_api';

EXEC hg_system.drop_schema_with_objects N'hg';

EXEC hg_system.drop_schema_with_objects N'hg_enum';

-- ** DROP: SYSTEM SCHEMA **--
DROP PROCEDURE IF EXISTS hg_system.drop_schema_with_objects;

DROP PROCEDURE IF EXISTS hg_system.remove_resource;

DROP
SCHEMA IF EXISTS hg_system;
