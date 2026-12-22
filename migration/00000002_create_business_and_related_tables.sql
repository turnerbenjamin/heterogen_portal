-- +goose Up
--** ENUM: BUSINESS TYPE **--
-- +goose StatementBegin
CREATE TABLE hg_enum.businesses_business_type (
    enum_value TINYINT NOT NULL,
    display_name NVARCHAR(255) NOT NULL,
    CONSTRAINT PK_hg_enum_businesses_business_type PRIMARY KEY (enum_value),
    CONSTRAINT UQ_hg_enum_businesses_business_type_display_name UNIQUE (display_name)
);

INSERT INTO
    hg_enum.businesses_business_type (enum_value, display_name)
VALUES
    (1, N'Merchant'),
    (2, N'Grower');

-- +goose StatementEnd
--** ENTITY: BUSINESSES **--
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
        '00000000-0000-0000-0000-000000000011',
        N'hg',
        N'businesses',
        1, -- table
        N'Business',
        N'Businesses',
        'trading_name'
    );

CREATE TABLE hg.businesses (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    reference NVARCHAR(8) NOT NULL UNIQUE,
    trading_name NVARCHAR(255) NOT NULL UNIQUE,
    business_type TINYINT NOT NULL,
    cph_number NVARCHAR(11) NULL,
    logo_url NVARCHAR(2048) NULL,
    description NVARCHAR(4000) NULL,
    email_address NVARCHAR(320) NULL,
    contact_number NVARCHAR(50) NULL,
    website_url NVARCHAR(2048) NULL,
    address_line_1 NVARCHAR(255) NOT NULL,
    address_line_2 NVARCHAR(255) NULL,
    town NVARCHAR(100) NULL,
    county NVARCHAR(100) NULL,
    country NVARCHAR(100) NULL,
    postcode NVARCHAR(20) NOT NULL,
    location GEOGRAPHY NOT NULL CONSTRAINT CK_Businesses_Location_IsPoint CHECK (Location.STGeometryType () = 'Point'),
    created_at DATETIMEOFFSET(7) NOT NULL,
    created_by_id UNIQUEIDENTIFIER NOT NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL,
    modified_by_id UNIQUEIDENTIFIER NOT NULL,
    CONSTRAINT FK_business_business_type FOREIGN KEY (business_type) REFERENCES hg_enum.businesses_business_type (enum_value),
    CONSTRAINT FK_business_created_by_id FOREIGN KEY (created_by_id) REFERENCES hg.users (id),
    CONSTRAINT FK_business_modified_by_id FOREIGN KEY (modified_by_id) REFERENCES hg.users (id)
);

CREATE
SPATIAL INDEX SIX_businesses_location ON hg.businesses (location);

--** RLS_DEFINITION: BUSINESSES **--
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Read Businesses [Global]',
        '00000000-0000-0000-0000-000000000011',
        1,
        1
    ),
    (
        N'Read Businesses [Record]',
        '00000000-0000-0000-0000-000000000011',
        1,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_businesses_read (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000011',
        '00000000-0000-0000-0000-000000000011',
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
        N'Create Businesses [Global]',
        '00000000-0000-0000-0000-000000000011',
        2,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_businesses_create (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000011',
        '00000000-0000-0000-0000-000000000011',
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
        N'Update Businesses [Global]',
        '00000000-0000-0000-0000-000000000011',
        3,
        1
    ),
    (
        N'Update Businesses [Record]',
        '00000000-0000-0000-0000-000000000011',
        3,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_businesses_update (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000011',
        '00000000-0000-0000-0000-000000000011',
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
        N'Delete Businesses [Global]',
        '00000000-0000-0000-0000-000000000011',
        4,
        1
    ),
    (
        N'Delete Businesses [Record]',
        '00000000-0000-0000-0000-000000000011',
        4,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_businesses_delete (@id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000011',
        '00000000-0000-0000-0000-000000000011',
        @id,
        4,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE
SECURITY POLICY hg.businesses_policy
ADD BLOCK PREDICATE hg.fn_businesses_create (id) ON hg.businesses AFTER
INSERT
,
ADD BLOCK PREDICATE hg.fn_businesses_update (id) ON hg.businesses BEFORE
UPDATE,
ADD BLOCK PREDICATE hg.fn_businesses_update (id) ON hg.businesses AFTER
UPDATE,
ADD BLOCK PREDICATE hg.fn_businesses_delete (id) ON hg.businesses BEFORE
DELETE
WITH
    (STATE = ON);

-- +goose StatementEnd
--** APP VIEW: BUSINESSES (PUBLIC) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.businesses AS
SELECT
    b.id,
    b.reference,
    b.trading_name,
    b.business_type,
    b.cph_number,
    b.logo_url,
    b.description,
    b.website_url,
    b.address_line_1,
    b.address_line_2,
    b.town,
    b.county,
    b.country,
    b.postcode,
    b.location,
    b.created_at,
    b.created_by_id,
    b.modified_at,
    b.modified_by_id
FROM
    hg.businesses AS b;

-- +goose StatementEnd
--** APP VIEW: BUSINESSES (PROTECTED) **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.businesses_protected AS
SELECT
    b.id,
    b.reference,
    b.trading_name,
    b.business_type,
    b.cph_number,
    b.logo_url,
    b.description,
    b.website_url,
    b.address_line_1,
    b.address_line_2,
    b.town,
    b.county,
    b.country,
    b.postcode,
    b.location,
    b.created_at,
    b.created_by_id,
    b.modified_at,
    b.modified_by_id,
    -- protected
    b.email_address,
    b.contact_number
FROM
    hg.businesses AS b
    CROSS APPLY hg.fn_businesses_read (b.id) AS a;

-- +goose StatementEnd
-- +goose StatementBegin
-- protected columns
DENY
SELECT
    ON hg.businesses (email_address, contact_number) TO standard_app_user;

-- +goose StatementEnd
--** ENTITY: FARM FIELDS **--
-- +goose StatementBegin
INSERT
    hg_system.resources (
        id,
        schema_name,
        table_name,
        table_type,
        display_name,
        plural_name,
        primary_column_name,
        agency_resource_id,
        agency_column_name
    )
VALUES
    (
        '00000000-0000-0000-0000-000000000012',
        N'hg',
        N'farm_fields',
        1, -- table
        N'Field',
        N'Fields',
        'reference',
        '00000000-0000-0000-0000-000000000011',
        'business_id'
    );

CREATE TABLE hg.farm_fields (
    id UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT (NEWID()),
    reference NVARCHAR(255) NOT NULL,
    business_id UNIQUEIDENTIFIER NOT NULL,
    location GEOGRAPHY NOT NULL CONSTRAINT CK_FarmFields_Location_IsPoint CHECK (Location.STGeometryType () = 'Point'),
    created_at DATETIMEOFFSET(7) NOT NULL,
    created_by_id UNIQUEIDENTIFIER NOT NULL,
    modified_at DATETIMEOFFSET(7) NOT NULL,
    modified_by_id UNIQUEIDENTIFIER NOT NULL,
    CONSTRAINT FK_field_business FOREIGN KEY (business_id) REFERENCES hg.businesses (id) ON DELETE CASCADE,
    CONSTRAINT FK_field_created_by_id FOREIGN KEY (created_by_id) REFERENCES hg.users (id),
    CONSTRAINT FK_field_modified_by_id FOREIGN KEY (modified_by_id) REFERENCES hg.users (id)
);

CREATE INDEX IX_farm_fields_business ON hg.farm_fields (business_id);

CREATE
SPATIAL INDEX SIX_farm_fields_location ON hg.farm_fields (location);

-- +goose StatementEnd
--** RLS_DEFINITION: FARM FIELDS **--
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Read Fields [Global]',
        '00000000-0000-0000-0000-000000000012',
        1,
        1
    ),
    (
        N'Read Fields [Record]',
        '00000000-0000-0000-0000-000000000012',
        1,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Create Fields [Global]',
        '00000000-0000-0000-0000-000000000012',
        2,
        1
    ),
    (
        N'Create Fields [Record]',
        '00000000-0000-0000-0000-000000000012',
        2,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_farm_fields_create (@business_id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000012',
        '00000000-0000-0000-0000-000000000011',
        @business_id,
        2,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Update Fields [Global]',
        '00000000-0000-0000-0000-000000000012',
        3,
        1
    ),
    (
        N'Update Fields [Record]',
        '00000000-0000-0000-0000-000000000012',
        3,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_farm_fields_update (@business_id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000012',
        '00000000-0000-0000-0000-000000000011',
        @business_id,
        3,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT
    hg_system.resource_permissions (display_name, resource_id, verb, scope)
VALUES
    (
        N'Delete Fields [Global]',
        '00000000-0000-0000-0000-000000000012',
        4,
        1
    ),
    (
        N'Delete Fields [Record]',
        '00000000-0000-0000-0000-000000000012',
        4,
        2
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE OR ALTER FUNCTION hg.fn_farm_fields_delete (@business_id UNIQUEIDENTIFIER) RETURNS
TABLE
WITH
    SCHEMABINDING AS RETURN
SELECT
    access_result
FROM
    hg.fn_resource_access (
        '00000000-0000-0000-0000-000000000012',
        '00000000-0000-0000-0000-000000000011',
        @business_id,
        4,
        1
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE
SECURITY POLICY hg.farm_fields_policy
ADD BLOCK PREDICATE hg.fn_farm_fields_create (business_id) ON hg.farm_fields AFTER
INSERT
,
ADD BLOCK PREDICATE hg.fn_farm_fields_update (business_id) ON hg.farm_fields BEFORE
UPDATE,
ADD BLOCK PREDICATE hg.fn_farm_fields_update (business_id) ON hg.farm_fields AFTER
UPDATE,
ADD BLOCK PREDICATE hg.fn_farm_fields_delete (business_id) ON hg.farm_fields BEFORE
DELETE
WITH
    (STATE = ON);

-- +goose StatementEnd
--** APP VIEW: FARM FIELDS **--
-- +goose StatementBegin
CREATE OR ALTER VIEW hg_api.farm_fields AS
SELECT
    ff.id,
    ff.reference,
    ff.business_id,
    ff.location,
    ff.created_at,
    ff.created_by_id,
    ff.modified_at,
    ff.modified_by_id
FROM
    hg.farm_fields AS ff;

-- +goose StatementEnd
-- +goose Down
-- ** DROP: SECURITY POLICIES **--
DROP
SECURITY POLICY IF EXISTS hg.businesses_policy;

DROP FUNCTION IF EXISTS hg.fn_businesses_read;

DROP FUNCTION IF EXISTS hg.fn_businesses_delete;

DROP FUNCTION IF EXISTS hg.fn_businesses_update;

DROP FUNCTION IF EXISTS hg.fn_businesses_create;

DROP
SECURITY POLICY IF EXISTS hg.farm_fields_policy;

DROP FUNCTION IF EXISTS hg.fn_farm_fields_delete;

DROP FUNCTION IF EXISTS hg.fn_farm_fields_update;

DROP FUNCTION IF EXISTS hg.fn_farm_fields_create;

-- ** DROP: VIEWS
DROP VIEW IF EXISTS hg_api.businesses;

DROP VIEW IF EXISTS hg_api.farm_fields;

-- ** DROP: ENTITIES ** --
DROP TABLE IF EXISTS hg.farm_fields;

DROP TABLE IF EXISTS hg.businesses;

-- ** DROP: RESOURCES ** --
EXEC hg_system.remove_resource '00000000-0000-0000-0000-000000000012';

-- farm_fields
EXEC hg_system.remove_resource '00000000-0000-0000-0000-000000000011';

-- businesses
-- ** DROP: ENUMS **--
DROP TABLE IF EXISTS hg_enum.businesses_business_type;
