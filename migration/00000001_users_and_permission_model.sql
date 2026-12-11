-- +goose Up

-- +goose StatementBegin
--** SCHEMA: INIT SCHEMAS **--
EXEC('CREATE SCHEMA hg AUTHORIZATION dbo');
EXEC('CREATE SCHEMA hg_api AUTHORIZATION dbo');
EXEC('CREATE SCHEMA hg_system AUTHORIZATION dbo');
EXEC('CREATE SCHEMA hg_enum AUTHORIZATION dbo');
-- +goose StatementEnd

--** PROC: DROP SCHEMA PROCEDURE **--
-- +goose StatementBegin
CREATE OR ALTER PROCEDURE hg_system.drop_schema_with_objects @schema_name SYSNAME
AS
BEGIN
    SET NOCOUNT ON;
    DECLARE @schema_id INT = SCHEMA_ID(@schema_name);
    IF @schema_id IS NULL RETURN;

    DECLARE @sql NVARCHAR(MAX) = N'', @pass INT = 0, @remaining INT = 1;

    -- Security policies first
    SELECT @sql += N'DROP SECURITY POLICY ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(name) + N';'
    FROM sys.security_policies WHERE schema_id = @schema_id;
    IF @sql <> N'' EXEC sys.sp_executesql @sql;

    -- Foreign keys on tables in this schema
    SET @sql = N'';
    SELECT @sql += N'ALTER TABLE ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(OBJECT_NAME(parent_object_id))
                 + N' DROP CONSTRAINT ' + QUOTENAME(name) + N';'
    FROM sys.foreign_keys WHERE SCHEMA_ID(OBJECT_SCHEMA_NAME(parent_object_id)) = @schema_id;
    IF @sql <> N'' EXEC sys.sp_executesql @sql;

    -- Everything else, retrying so schema-bound dependencies resolve
    WHILE @remaining > 0 AND @pass < 10
    BEGIN
        SET @pass += 1;

        DECLARE @drop NVARCHAR(MAX);
        DECLARE c CURSOR LOCAL FAST_FORWARD FOR
            SELECT N'DROP ' +
                   CASE o.type WHEN 'P' THEN N'PROCEDURE' WHEN 'V' THEN N'VIEW'
                               WHEN 'U' THEN N'TABLE'     WHEN 'SN' THEN N'SYNONYM'
                               ELSE N'FUNCTION' END
                   + N' ' + QUOTENAME(@schema_name) + N'.' + QUOTENAME(o.name) + N';'
            FROM sys.objects AS o
            WHERE o.schema_id = @schema_id AND o.type IN ('P','V','FN','IF','TF','U','SN')
            ORDER BY CASE o.type WHEN 'P' THEN 1 WHEN 'V' THEN 2 WHEN 'U' THEN 4 ELSE 3 END;

        OPEN c;
        FETCH NEXT FROM c INTO @drop;
        WHILE @@FETCH_STATUS = 0
        BEGIN
            BEGIN TRY EXEC sys.sp_executesql @drop; END TRY
            BEGIN CATCH END CATCH;
            FETCH NEXT FROM c INTO @drop;
        END;
        CLOSE c; DEALLOCATE c;

        SELECT @remaining = COUNT(*) FROM sys.objects
        WHERE schema_id = @schema_id AND type IN ('P','V','FN','IF','TF','U','SN');
    END;

    IF @remaining > 0
        THROW 50500, 'Could not drop all objects in schema', 1;

    SET @sql = N'DROP SCHEMA IF EXISTS ' + QUOTENAME(@schema_name) + N';';
    EXEC sys.sp_executesql @sql;
END;
-- +goose StatementEnd

-- +goose StatementBegin
--** PROC: REMOVE RESOURCE **--
CREATE OR ALTER PROCEDURE hg_system.remove_resource @resource_id UNIQUEIDENTIFIER
AS
BEGIN
    SET NOCOUNT ON; SET XACT_ABORT ON;
    BEGIN TRAN;

    DELETE g
    FROM hg_system.resource_permission_grants AS g
    JOIN hg_system.resource_permissions AS p ON p.id = g.resource_permission_id
    WHERE p.resource = @resource_id;

    DELETE hg_system.resource_permissions WHERE resource = @resource_id;
    DELETE hg_system.agency               WHERE resource = @resource_id;
    DELETE hg_system.resource_columns     WHERE resource = @resource_id;
    DELETE hg_system.resources            WHERE id       = @resource_id;

    COMMIT;
END;
-- +goose StatementEnd

-- +goose StatementBegin
--** PROC: DROP ROLE PROCEDURE **--
CREATE OR ALTER PROCEDURE hg_system.drop_role_with_members @role_name SYSNAME
AS
BEGIN
    SET NOCOUNT ON;
    DECLARE @sql NVARCHAR(MAX) = N'';

    SELECT @sql += N'ALTER ROLE ' + QUOTENAME(r.name)
                 + N' DROP MEMBER ' + QUOTENAME(m.name) + N';'
    FROM sys.database_role_members AS rm
    JOIN sys.database_principals  AS r ON r.principal_id = rm.role_principal_id
    JOIN sys.database_principals  AS m ON m.principal_id = rm.member_principal_id
    WHERE r.name = @role_name AND r.type = 'R';

    IF @sql <> N'' EXEC sys.sp_executesql @sql;

    SET @sql = N'DROP ROLE IF EXISTS ' + QUOTENAME(@role_name) + N';';
    EXEC sys.sp_executesql @sql;
END;
-- +goose StatementEnd

-- +goose StatementBegin
--** ENUM: RESOURCE PERMISSIONS SCOPE **--
CREATE TABLE hg_enum.resource_permissions_scope (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,

    CONSTRAINT PK_hg_enum_resource_permissions_scope
        PRIMARY KEY (enum_value),

    CONSTRAINT UQ_hg_enum_resource_permissions_scope
        UNIQUE (display_name)
);
DECLARE @resource_permissions_scope_global TINYINT = 1
DECLARE @resource_permissions_scope_record TINYINT = 2
INSERT INTO hg_enum.resource_permissions_scope(
    enum_value,
    display_name
)

VALUES
    (@resource_permissions_scope_global, N'Global'),
    (@resource_permissions_scope_record, N'Record');


--** ENUM: RESOURCE PERMISSIONS VERB **--
CREATE TABLE hg_enum.resource_permissions_verb (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,

    CONSTRAINT PK_hg_enum_resource_permissions_verb
        PRIMARY KEY (enum_value),

    CONSTRAINT UQ_hg_enum_resource_permissions_verb_display_name
        UNIQUE (display_name)
);

INSERT INTO hg_enum.resource_permissions_verb(
    enum_value,
    display_name
)
VALUES
    (1, N'Read'),
    (2, N'Create'),
    (3, N'Update'),
    (4, N'Delete');


--** SYSTEM TABLE: RESOURCES **--
CREATE TABLE hg_system.resources (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    schema_name NVARCHAR(50) NOT NULL,
    table_name NVARCHAR(50) NOT NULL,
    display_name NVARCHAR(50) NOT NULL,
    plural_name NVARCHAR(50) NOT NULL,
    primary_column_name NVARCHAR(256) NOT NULL,
    agency_resource_id  UNIQUEIDENTIFIER NULL REFERENCES hg_system.resources(id),
    agency_column_name  SYSNAME NULL,

    CONSTRAINT UQ_resources_table UNIQUE (schema_name, table_name),
    CONSTRAINT CK_resources_agency CHECK (
        (agency_resource_id IS NULL AND agency_column_name IS NULL)
        OR (agency_resource_id IS NOT NULL AND agency_column_name IS NOT NULL))
)


--** SYSTEM TABLE: RESOURCE COLUMNS **--
CREATE TABLE hg_system.resource_columns (
    resource     UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.resources(id),
    column_name  SYSNAME NOT NULL,
    display_name NVARCHAR(128) NOT NULL,
    CONSTRAINT PK_resource_columns PRIMARY KEY (resource, column_name)
);

--** ENTITY: USERS **--
INSERT hg_system.resources (id, schema_name, table_name, display_name, plural_name, primary_column_name)
VALUES ('00000000-0000-0000-0000-000000000001', N'hg', N'users', N'User', N'Users', 'display_name');

CREATE TABLE hg.users (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    oid UNIQUEIDENTIFIER NOT NULL CONSTRAINT UQ_users_oid UNIQUE,

    display_name NVARCHAR(128) NOT NULL
        CONSTRAINT UQ_users_display_name UNIQUE
        CONSTRAINT CK_users_display_name CHECK (LEN(display_name) > 0),

    given_name NVARCHAR(64) NOT NULL CHECK (LEN(given_name) > 0),
    family_name NVARCHAR(64) NOT NULL CHECK (LEN(family_name) > 0),
    email_address NVARCHAR(320) NOT NULL CHECK (LEN(email_address) > 0),

    created_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_users_created_at DEFAULT SYSUTCDATETIME(),
    created_by_id UNIQUEIDENTIFIER NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL CONSTRAINT DF_users_modified_at DEFAULT SYSUTCDATETIME(),
    modified_by_id UNIQUEIDENTIFIER NULL,
    
    CONSTRAINT FK_users_created_by_id FOREIGN KEY (created_by_id) REFERENCES hg.users(id),
    CONSTRAINT FK_users_modified_by_id FOREIGN KEY (modified_by_id) REFERENCES hg.users(id)
);
-- +goose StatementEnd

--** SYSTEM TABLE: SECURITY ROLES **--
-- +goose StatementBegin
CREATE TABLE hg_system.security_roles
(
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0),
    created_at DATETIMEOFFSET(7) NOT NULL,
    created_by_id UNIQUEIDENTIFIER NOT NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL,
    modified_by_id UNIQUEIDENTIFIER NOT NULL,
    CONSTRAINT FK_security_roles_created_by  FOREIGN KEY (created_by_id)  REFERENCES hg.users(id),
    CONSTRAINT FK_security_roles_modified_by FOREIGN KEY (modified_by_id) REFERENCES hg.users(id)
);
-- +goose StatementEnd

--** INTERSECT: USERS::SECURITY ROLES [USER SECURITY ROLE GRANTS] **--
-- +goose StatementBegin
CREATE TABLE hg_system.users_security_roles
(
    user_id UNIQUEIDENTIFIER NOT NULL,
    security_role_id UNIQUEIDENTIFIER NOT NULL,

    CONSTRAINT PK_users_security_roles PRIMARY KEY (user_id, security_role_id),
    CONSTRAINT FK_users_security_roles_user FOREIGN KEY (user_id) REFERENCES hg.users(id),
    CONSTRAINT FK_users_security_roles_security_role FOREIGN KEY (security_role_id) REFERENCES hg_system.security_roles(id)
);
CREATE INDEX IX_users_security_roles_security_role_id
    ON hg_system.users_security_roles (security_role_id, user_id);
-- +goose StatementEnd


--** SYSTEM TABLE: USER RECORD AGENCY**--
-- +goose StatementBegin
CREATE TABLE hg_system.agency (
    user_id   UNIQUEIDENTIFIER NOT NULL,
    resource  UNIQUEIDENTIFIER NOT NULL,
    record_id UNIQUEIDENTIFIER NOT NULL,

    CONSTRAINT PK_agency PRIMARY KEY (user_id, resource, record_id),
    CONSTRAINT FK_agency_user     FOREIGN KEY (user_id)  REFERENCES hg.users(id),
    CONSTRAINT FK_agency_resource FOREIGN KEY (resource) REFERENCES hg_system.resources(id)
);

CREATE INDEX IX_agency_resource_record ON hg_system.agency (resource, record_id);
-- +goose StatementEnd

--** SYSTEM TABLE: RESOURCE PERMISSIONS **--
-- +goose StatementBegin
CREATE TABLE hg_system.resource_permissions
(
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0),
    resource UNIQUEIDENTIFIER NOT NULL,
    verb TINYINT NOT NULL,
    scope TINYINT NOT NULL,
    CONSTRAINT UQ_resource_permissions_definition UNIQUE (resource, verb, scope),
    CONSTRAINT FK_resource_permissions_resource FOREIGN KEY (resource) REFERENCES hg_system.resources(id),
    CONSTRAINT FK_resource_permissions_verb  FOREIGN KEY (verb)  REFERENCES hg_enum.resource_permissions_verb(enum_value),
    CONSTRAINT FK_resource_permissions_scope FOREIGN KEY (scope) REFERENCES hg_enum.resource_permissions_scope(enum_value),
);
-- +goose StatementEnd


--** INTERSECT: SECURITY_ROLES::RESOURCE PERMISSIONS [RESOURCE PERMISSION GRANTS] **--
-- +goose StatementBegin
CREATE TABLE hg_system.resource_permission_grants
(
    security_role_id UNIQUEIDENTIFIER NOT NULL,
    resource_permission_id UNIQUEIDENTIFIER NOT NULL,

    CONSTRAINT PK_security_roles_permissions
        PRIMARY KEY (security_role_id, resource_permission_id),

    CONSTRAINT FK_permission_grants_security_role
        FOREIGN KEY (security_role_id)
        REFERENCES hg_system.security_roles(id),

    CONSTRAINT FK_resource_permission_grants_resource_permission
        FOREIGN KEY (resource_permission_id)
        REFERENCES hg_system.resource_permissions(id)
);
-- +goose StatementEnd


--** SYSTEM VIEW: USER RESOURCE PERMISSIONS VIEW **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_system.user_resource_permissions
WITH SCHEMABINDING
AS
SELECT usr.user_id,
       p.resource,
       p.verb,
       p.scope,
       pg.security_role_id,
       pg.resource_permission_id
FROM hg_system.users_security_roles         AS usr
JOIN hg_system.resource_permission_grants            AS pg ON pg.security_role_id = usr.security_role_id
JOIN hg_system.resource_permissions         AS p  ON p.id = pg.resource_permission_id;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE CLUSTERED INDEX UX_user_resource_permissions
    ON hg_system.user_resource_permissions (user_id, resource, verb, scope, security_role_id, resource_permission_id);
-- +goose StatementEnd

--** ROLE: HG ADMIN ROLE **--
-- +goose StatementBegin
CREATE ROLE privileged_app_user;
CREATE ROLE standard_app_user;
-- +goose StatementEnd

--** FUNCTION: RESOURCE ACCESS **--
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_resource_access
(
    @permission_resource UNIQUEIDENTIFIER,  -- resource the permission is defined on (e.g. seed_lots)
    @agency_resource     UNIQUEIDENTIFIER,  -- resource agency is held over (e.g. businesses); same as above for direct ownership
    @agency_record_id    UNIQUEIDENTIFIER,  -- the row's own id, or its parent key (e.g. issued_by_id)
    @verb                TINYINT,
    @allow_record_scope  BIT
)
RETURNS TABLE
WITH SCHEMABINDING
AS
RETURN
(
    SELECT 1 AS access_result
    WHERE (
        IS_MEMBER('privileged_app_user') = 1
        AND SESSION_CONTEXT(N'UserId') IS NULL
    ) OR IS_MEMBER('dbo') = 1

    -- Global grant: no reference to the row
    OR EXISTS (
        SELECT 1
        FROM hg_system.user_resource_permissions AS up WITH (NOEXPAND)
        WHERE up.user_id  = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
          AND up.resource = @permission_resource
          AND up.verb     = @verb
          AND up.scope    = 1
    )

    -- Record grant: role permission (static) + agency over the owning record (per-row seek)
    OR (
        @allow_record_scope = 1
        AND EXISTS (
            SELECT 1
            FROM hg_system.user_resource_permissions AS up WITH (NOEXPAND)
            WHERE up.user_id  = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
              AND up.resource = @permission_resource
              AND up.verb     = @verb
              AND up.scope    = 2
        )
        AND EXISTS (
            SELECT 1
            FROM hg_system.agency AS a
            WHERE a.user_id   = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
              AND a.resource  = @agency_resource
              AND a.record_id = @agency_record_id
        )
    )
);
-- +goose StatementEnd

--** RLS_DEFINITION: USERS **--
-- +goose StatementBegin
INSERT hg_system.resource_permissions (display_name, resource, verb, scope)
VALUES (N'Read Users [Global]', '00000000-0000-0000-0000-000000000001', 1, 1),
       (N'Read Users [Record]', '00000000-0000-0000-0000-000000000001', 1, 2);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_read(@id UNIQUEIDENTIFIER)
RETURNS TABLE WITH SCHEMABINDING AS
RETURN SELECT access_result FROM hg.fn_resource_access(
    '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', @id, 1, 1);
-- +goose StatementEnd


-- +goose StatementBegin
INSERT hg_system.resource_permissions (display_name, resource, verb, scope)
VALUES (N'Create Users [Global]', '00000000-0000-0000-0000-000000000001', 2, 1);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_create(@id UNIQUEIDENTIFIER)
RETURNS TABLE WITH SCHEMABINDING AS
RETURN SELECT access_result FROM hg.fn_resource_access(
    '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', @id, 2, 0);
-- +goose StatementEnd

-- +goose StatementBegin
INSERT hg_system.resource_permissions (display_name, resource, verb, scope)
VALUES (N'Update Users [Global]', '00000000-0000-0000-0000-000000000001', 3, 1),
       (N'Update Users [Record]', '00000000-0000-0000-0000-000000000001', 3, 2);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_update(@id UNIQUEIDENTIFIER)
RETURNS TABLE WITH SCHEMABINDING AS
RETURN SELECT access_result FROM hg.fn_resource_access(
    '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', @id, 3, 1);
-- +goose StatementEnd

-- +goose StatementBegin
INSERT hg_system.resource_permissions (display_name, resource, verb, scope)
VALUES (N'Delete Users [Global]', '00000000-0000-0000-0000-000000000001', 4, 1),
       (N'Delete Users [Record]', '00000000-0000-0000-0000-000000000001', 4, 2);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_users_delete(@id UNIQUEIDENTIFIER)
RETURNS TABLE WITH SCHEMABINDING AS
RETURN SELECT access_result FROM hg.fn_resource_access(
    '00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', @id, 4, 1);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE SECURITY POLICY hg.users_policy
    ADD BLOCK PREDICATE hg.fn_users_create(id) ON hg.users AFTER INSERT,
    ADD BLOCK PREDICATE hg.fn_users_update(id) ON hg.users BEFORE UPDATE,
    ADD BLOCK PREDICATE hg.fn_users_update(id) ON hg.users AFTER UPDATE,
    ADD BLOCK PREDICATE hg.fn_users_delete(id) ON hg.users BEFORE DELETE
WITH (STATE = ON);
-- +goose StatementEnd


-- +goose StatementBegin
--** ROLE: APP ROLE **--
DENY SELECT, INSERT, UPDATE, DELETE ON SCHEMA::hg        TO standard_app_user;
DENY SELECT, INSERT, UPDATE, DELETE ON SCHEMA::hg_system TO standard_app_user;
DENY SELECT, INSERT, UPDATE, DELETE ON SCHEMA::hg_enum   TO standard_app_user;
GRANT SELECT, EXECUTE ON SCHEMA::hg_api TO standard_app_user;
-- +goose StatementEnd


--** APP VIEW: USERS (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.users AS
SELECT u.id,
       u.display_name,
       u.created_at,
       u.created_by_id,
       u.modified_at,
       u.modified_by_id
FROM hg.users AS u;
-- +goose StatementEnd

--** APP VIEW: USERS (PROTECTED) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.users_protected AS
SELECT u.id,
       u.display_name,
       u.created_at,
       u.created_by_id,
       u.modified_at,
       u.modified_by_id,
       u.oid,
       u.given_name,
       u.family_name,
       u.email_address
FROM hg.users AS u
CROSS APPLY hg.fn_users_read(u.id) AS a;
-- +goose StatementEnd

--** SYSTEM TABLE: MISC PERMISSIONS **--
-- +goose StatementBegin
CREATE TABLE hg_system.misc_permissions (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY,
    display_name NVARCHAR(128) NOT NULL UNIQUE CHECK (LEN(display_name) > 0)
);
-- +goose StatementEnd

--** INTERSECT: SECURITY_ROLES::MISC PERMISSIONS [MISC PERMISSION GRANTS] **--
-- +goose StatementBegin
CREATE TABLE hg_system.misc_permission_grants (
    security_role_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.security_roles(id),
    misc_permission_id UNIQUEIDENTIFIER NOT NULL REFERENCES hg_system.misc_permissions(id),
    CONSTRAINT PK_misc_permission_grants PRIMARY KEY (security_role_id, misc_permission_id)
);
-- +goose StatementEnd

--** SYSTEM VIEW: USER MISC PERMISSIONS VIEW **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_system.user_misc_permissions WITH SCHEMABINDING AS
SELECT usr.user_id, g.misc_permission_id, g.security_role_id
FROM hg_system.users_security_roles AS usr
JOIN hg_system.misc_permission_grants AS g ON g.security_role_id = usr.security_role_id;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE CLUSTERED INDEX UX_user_misc_permissions
    ON hg_system.user_misc_permissions (user_id, misc_permission_id, security_role_id);
-- +goose StatementEnd


--** FUNCTION: HAS MISC PERMISSION **--
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_has_misc_permission(@misc_permission_id UNIQUEIDENTIFIER)
RETURNS TABLE WITH SCHEMABINDING AS
RETURN SELECT 1 AS access_result
WHERE IS_MEMBER('privileged_app_user') = 1
   OR EXISTS (
        SELECT 1 FROM hg_system.user_misc_permissions WITH (NOEXPAND)
        WHERE user_id = TRY_CONVERT(UNIQUEIDENTIFIER, SESSION_CONTEXT(N'UserId'))
          AND misc_permission_id = @misc_permission_id);
-- +goose StatementEnd


--** MISC PERMISSION PROCEDURE: ASSIGN SECURITY ROLE **--
-- +goose StatementBegin
INSERT hg_system.misc_permissions (id, display_name)
VALUES ('00000000-0000-0000-0001-000000000001', N'assign_security_role');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR ALTER PROCEDURE hg_system.assign_security_role
    @actor_id         UNIQUEIDENTIFIER,
    @user_id          UNIQUEIDENTIFIER,
    @security_role_id UNIQUEIDENTIFIER
AS
BEGIN
    SET NOCOUNT ON; SET XACT_ABORT ON;

    DECLARE @permission UNIQUEIDENTIFIER = '00000000-0000-0000-0001-000000000001';  -- assign_security_role

    -- Check the acting user directly. Do not use fn_has_misc_permission here,
    -- because it returns true for every privileged_app_user member, which is every caller of this proc.
    IF NOT EXISTS (
        SELECT 1 FROM hg_system.user_misc_permissions WITH (NOEXPAND)
        WHERE user_id = @actor_id AND misc_permission_id = @permission)
        THROW 50403, 'Not permitted', 1;

    IF NOT EXISTS (SELECT 1 FROM hg.users WHERE id = @user_id)
        THROW 50404, 'User not found', 1;
    IF NOT EXISTS (SELECT 1 FROM hg_system.security_roles WHERE id = @security_role_id)
        THROW 50404, 'Security role not found', 1;

    IF NOT EXISTS (
        SELECT 1 FROM hg_system.users_security_roles
        WHERE user_id = @user_id AND security_role_id = @security_role_id)
        INSERT hg_system.users_security_roles (user_id, security_role_id)
        VALUES (@user_id, @security_role_id);
END;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON hg_system.assign_security_role TO privileged_app_user;
DENY  EXECUTE ON SCHEMA::hg_system TO standard_app_user;

GRANT SELECT, INSERT, UPDATE, DELETE
ON SCHEMA::hg
TO privileged_app_user;
-- +goose StatementEnd


-- +goose Down
-- ** DROP: SECURITY POLICIES **--
DROP SECURITY POLICY IF EXISTS hg.users_policy;
DROP FUNCTION IF EXISTS hg.fn_users_delete;
DROP FUNCTION IF EXISTS hg.fn_users_update;
DROP FUNCTION IF EXISTS hg.fn_users_create;
DROP FUNCTION IF EXISTS hg.fn_users_read;

-- ** DROP: SECURITY FUNCTIONS **--
DROP FUNCTION IF EXISTS hg.fn_resource_access;
DROP FUNCTION IF EXISTS hg.fn_has_misc_permission;

-- ** DROP: MISC PROCEDURES ** --
DROP PROCEDURE IF EXISTS hg_system.assign_security_role;

-- ** DROP: VIEWS **--
DROP VIEW IF EXISTS hg_api.users;
DROP VIEW IF EXISTS hg_system.user_resource_permissions;
DROP VIEW IF EXISTS hg_system.user_misc_permissions ;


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

-- ** DROP: ROLES **--
EXEC hg_system.drop_role_with_members N'standard_app_user';
EXEC hg_system.drop_role_with_members N'privileged_app_user';

DROP PROCEDURE IF EXISTS hg_system.drop_role_with_members;

-- ** DROP: SCHEMAS **--
EXEC hg_system.drop_schema_with_objects N'hg_api';
EXEC hg_system.drop_schema_with_objects N'hg';
EXEC hg_system.drop_schema_with_objects N'hg_enum';

-- ** DROP: SYSTEM SCHEMA **--
DROP PROCEDURE IF EXISTS hg_system.drop_schema_with_objects;
DROP PROCEDURE IF EXISTS hg_system.remove_resource;

DROP SCHEMA IF EXISTS hg_system;
