package config

import (
	"flag"
	"fmt"
	"uuid"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/turnerbenjamin/heterogen_portal/cmd/dataseeder/model"
)

type TestUserOids struct {
	TestUser1 uuid.UUID
	TestUser2 uuid.UUID
}

type AppUserUmis struct {
	Standard   string
	Privileged string
}

type Config struct {
	ServerDsn    string
	SeedUser     model.User
	TestUserOids TestUserOids
	AppUserUmis  AppUserUmis
}

func ParseConfig() (*Config, error) {
	serverDsn := flag.String("server-dsn", "", "server dsn")

	seedUserOid := flag.String("seed-user-oid", "", "seed user oid")
	seedUserGivenName := flag.String("seed-user-given-name", "", "seed user given name")
	seedUserFamilyName := flag.String("seed-user-family-name", "", "seed user family name")
	seedUserDisplayName := flag.String("seed-user-display-name", "", "seed user display name")
	seedUserEmail := flag.String("seed-user-email", "", "seed user email")

	testUser1OidRaw := flag.String("test-user-1-oid", "", "test user 1 oid")
	testUser2OidRaw := flag.String("test-user-2-oid", "", "test user 2 oid")

	standardAppUserUmi := flag.String("standard-app-user-umi", "", "standard app user umi")
	privilegedAppUserUmi := flag.String("privileged-app-user-umi", "", "privileged app user umi")

	flag.Parse()

	if serverDsn == nil || *serverDsn == "" {
		return nil, fmt.Errorf("unable to read server dsn from args")
	}

	if seedUserOid == nil || *seedUserOid == "" {
		return nil, fmt.Errorf("unable to read seed user oid from args")
	}
	oid, err := uuid.Parse(*seedUserOid)
	if err != nil {
		return nil, fmt.Errorf("unable to parse seed user oid: %v", err)
	}

	if seedUserGivenName == nil || *seedUserGivenName == "" {
		return nil, fmt.Errorf("unable to read seed user given name from args")
	}

	if seedUserFamilyName == nil || *seedUserFamilyName == "" {
		return nil, fmt.Errorf("unable to read seed user family name from args")
	}

	if seedUserDisplayName == nil || *seedUserDisplayName == "" {
		return nil, fmt.Errorf("unable to read seed user display name from args")
	}

	if seedUserEmail == nil || *seedUserEmail == "" {
		return nil, fmt.Errorf("unable to read seed user email from args")
	}

	if testUser1OidRaw == nil || *testUser1OidRaw == "" {
		return nil, fmt.Errorf("unable to read test user 1 oid from args")
	}

	if testUser2OidRaw == nil || *testUser2OidRaw == "" {
		return nil, fmt.Errorf("unable to read test user 2 oid from args")
	}

	if standardAppUserUmi == nil || *standardAppUserUmi == "" {
		return nil, fmt.Errorf("unable to read standard app user umi from args")
	}

	if privilegedAppUserUmi == nil || *privilegedAppUserUmi == "" {
		return nil, fmt.Errorf("unable to read privileged app user umi from args")
	}

	testUser1Oid, err := uuid.Parse(*testUser1OidRaw)
	if err != nil {
		return nil, fmt.Errorf("unable to parse test user 1 id as uuid: %w", err)
	}

	testUser2Oid, err := uuid.Parse(*testUser2OidRaw)
	if err != nil {
		return nil, fmt.Errorf("unable to parse test user 1 id as uuid: %w", err)
	}

	return &Config{
		ServerDsn: *serverDsn,
		SeedUser: model.User{
			Oid:          mssql.UniqueIdentifier(oid),
			GivenName:    *seedUserGivenName,
			FamilyName:   *seedUserFamilyName,
			DisplayName:  *seedUserDisplayName,
			EmailAddress: *seedUserEmail,
		},
		TestUserOids: TestUserOids{
			TestUser1: testUser1Oid,
			TestUser2: testUser2Oid,
		},
		AppUserUmis: AppUserUmis{
			Standard:   *standardAppUserUmi,
			Privileged: *privilegedAppUserUmi,
		},
	}, nil
}
