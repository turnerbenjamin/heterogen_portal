BEGIN TRAN;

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

END CATCH;