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
  hg.users
WHERE
  oid = @oid