package config

import (
	"flag"
	"fmt"
	"uuid"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/turnerbenjamin/heterogen_portal/cmd/dataseeder/model"
)

type Config struct {
	ServerDsn    string
	SeedUser     model.User
	TestUser1Oid string
	TestUser2Oid string
}

func ParseConfig() (*Config, error) {
	serverDsn := flag.String("server-dsn", "", "server dsn")

	seedUserOid := flag.String("seed-user-oid", "", "seed user oid")
	seedUserGivenName := flag.String("seed-user-given-name", "", "seed user given name")
	seedUserFamilyName := flag.String("seed-user-family-name", "", "seed user family name")
	seedUserDisplayName := flag.String("seed-user-display-name", "", "seed user display name")
	seedUserEmail := flag.String("seed-user-email", "", "seed user email")

	testUser1Oid := flag.String("test-user-1-oid", "", "test user 1 oid")
	testUser2Oid := flag.String("test-user-2-oid", "", "test user 1 oid")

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

	if testUser1Oid == nil || *testUser1Oid == "" {
		return nil, fmt.Errorf("unable to read test user 1 oid from args")
	}

	if testUser2Oid == nil || *testUser2Oid == "" {
		return nil, fmt.Errorf("unable to read test user 2 oid from args")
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
		TestUser1Oid: *testUser1Oid,
		TestUser2Oid: *testUser2Oid,
	}, nil
}
