package main

import (
	"context"
	"fmt"
	"log"
	"uuid"

	"github.com/turnerbenjamin/heterogen_portal/cmd/dataseeder/config"
	"github.com/turnerbenjamin/heterogen_portal/cmd/dataseeder/db"
	"github.com/turnerbenjamin/heterogen_portal/cmd/dataseeder/model"
)

func main() {
	config, err := config.ParseConfig()
	if err != nil {
		log.Fatalf("unable to seed data: %v", err)
	}

	repo, err := db.SetUpDB(config.ServerDsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}

	err = setUpAppUsers(repo, config.AppUserUmis)
	if err != nil {
		log.Fatal(err)
	}

	seedUserId, err := seedUser(repo, config.SeedUser)
	if err != nil {
		log.Fatal(err)
	}

	testUser1Id, err := seedTestUser(repo, "Test User 1", config.TestUserOids.TestUser1)
	if err != nil {
		log.Fatal(err)
	}

	testUser2Id, err := seedTestUser(repo, "Test User 2", config.TestUserOids.TestUser2)
	if err != nil {
		log.Fatal(err)
	}

	_, err = buildSystemAdminPermission(repo, seedUserId)
	if err != nil {
		log.Fatal(err)
	}

	_, err = buildPortalAdminRole(repo, seedUserId, testUser1Id)
	if err != nil {
		log.Fatal(err)
	}

	_, err = buildAppUserRole(repo, seedUserId, testUser2Id)
	if err != nil {
		log.Fatal(err)
	}
}

func setUpAppUsers(repo *db.Repo, appUserUmis config.AppUserUmis) error {
	fmt.Printf("setting up app users\n")

	_, err := repo.Users.UpsertAppUser(
		context.TODO(),
		appUserUmis.Standard,
		"standard_app_user",
	)
	if err != nil {
		return err
	}
	_, err = repo.Users.UpsertAppUser(
		context.TODO(),
		appUserUmis.Privileged,
		"privileged_app_user",
	)
	if err != nil {
		return err
	}

	fmt.Printf("successfully set up app users\n")
	return nil
}

func seedUser(repo *db.Repo, seedUser model.User) (uuid.UUID, error) {
	fmt.Printf("upserting seed user\n")

	id, err := repo.Users.UpsertUser(
		context.TODO(),
		uuid.UUID(seedUser.Oid),
		seedUser.GivenName,
		seedUser.FamilyName,
		seedUser.DisplayName,
		seedUser.EmailAddress,
	)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("unable to create seed user: %v", err)
	}

	fmt.Printf("seed user upserted [%s]\n", id)
	return id, nil
}

func seedTestUser(repo *db.Repo, displayName string, testUser1Oid uuid.UUID) (uuid.UUID, error) {
	fmt.Printf("upserting test user\n")

	id, err := repo.Users.UpsertUser(
		context.TODO(),
		testUser1Oid,
		"Test",
		"User",
		displayName,
		"test@user.co.uk",
	)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("unable to create test user: %v", err)
	}

	fmt.Printf("test user '%s' upserted [%s]\n", displayName, id)

	return id, nil
}

func buildSystemAdminPermission(repo *db.Repo, seedUserId uuid.UUID) (uuid.UUID, error) {
	fmt.Printf("upserting system admin role\n")

	sysAdminRoleId, err := repo.Privileges.UpsertSystemAdminRole(
		context.TODO(),
		"System Administrator",
		seedUserId,
	)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("unable to create system admin role: %v", err)
	}

	fmt.Printf("System Administrator role upserted [%s]\n", sysAdminRoleId)
	return sysAdminRoleId, err
}

func buildPortalAdminRole(repo *db.Repo, seedUserId uuid.UUID, testUserId uuid.UUID) (uuid.UUID, error) {
	fmt.Printf("upserting portal admin role\n")

	adminRoleId, err := repo.Privileges.UpsertPortalAdminRole(
		context.TODO(),
		"Portal Administrator",
		seedUserId,
		testUserId,
	)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("unable to create portal admin role: %v", err)
	}

	fmt.Printf("Portal Administrator role upserted [%s]\n", adminRoleId)
	return adminRoleId, err
}

func buildAppUserRole(repo *db.Repo, seedUserId uuid.UUID, testUserId uuid.UUID) (uuid.UUID, error) {
	fmt.Printf("upserting app user role\n")

	appUserRoleId, err := repo.Privileges.UpsertAppUserRole(
		context.TODO(),
		"App User",
		[]string{"businesses", "farm_fields"},
		[]string{},
		seedUserId,
		testUserId,
	)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("unable to create app user role: %v", err)
	}

	fmt.Printf("App user role upserted [%s]\n", appUserRoleId)
	return appUserRoleId, err
}
