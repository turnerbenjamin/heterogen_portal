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
  WITHOUT_ARRAY_WRAPPER;