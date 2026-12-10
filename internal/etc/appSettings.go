package etc

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

var (
	ErrInvalidDotenvFile = errors.New("invalid dotenv file. Each line should contain a key and value separated by whitespace")

	ErrUnableToReadAppUrlBase             = errors.New("unable to read app url base")
	ErrUnableToReadAppJwtSecret           = errors.New("unable to read app jwt secret")
	ErrUnableToReadOidcStateSecret        = errors.New("unable to read oidc state secret")
	ErrUnableToReadQueryTokenSecret       = errors.New("unable to read query token secret")
	ErrUnableToReadDbAddress              = errors.New("unable to read db address")
	ErrUnableToReadDbName                 = errors.New("unable to read db name")
	ErrUnableToReadStandardAppUmi         = errors.New("unable to read standard app identity")
	ErrUnableToReadPrivilegedAppUmi       = errors.New("unable to read privileged app identity")
	ErrUnableToReadUserPortalClientId     = errors.New("unable to read user portal client id")
	ErrUnableToReadUserPortalClientSecret = errors.New("unable to read user portal client secret")
	ErrUnableToReadUserPortalIssuerUrl    = errors.New("unable to read user portal issuer url")
)

type AppSettings struct {
	IsRunningLocally bool
	AppUrlBase       string
	AppJwtSecret     []byte
	OidcStateSecret  []byte
	QueryTokenSecret []byte

	SqlServerAddress      string
	SqlServerDatabaseName string

	StandardAppUmi   string
	PrivilegedAppUmi string

	UserPortalClientId     string
	UserPortalClientSecret string
	UserPortalIssuerUrl    string
}

func GetAppSettings(
	ctx context.Context,
	dotenvPath string,
) (*AppSettings, error) {
	var ok bool
	settings := AppSettings{}

	flag.BoolVar(&settings.IsRunningLocally, "local", false, "specify that running locally")
	flag.Parse()

	if settings.IsRunningLocally {
		err := parseDotEnv(dotenvPath)
		if err != nil {
			return nil, err
		}
	}

	if settings.AppUrlBase, ok = os.LookupEnv("APP_URL_BASE"); !ok {
		return nil, ErrUnableToReadAppUrlBase
	}

	appJWTSecret := ""
	if appJWTSecret, ok = os.LookupEnv("APP_JWT_SECRET"); !ok {
		return nil, ErrUnableToReadAppJwtSecret
	}
	settings.AppJwtSecret = []byte(appJWTSecret)

	oidcStateSecret := ""
	if oidcStateSecret, ok = os.LookupEnv("OIDC_STATE_SECRET"); !ok {
		return nil, ErrUnableToReadOidcStateSecret
	}
	settings.OidcStateSecret = []byte(oidcStateSecret)

	queryTokenSecret := ""
	if queryTokenSecret, ok = os.LookupEnv("QUERY_TOKEN_SECRET"); !ok {
		return nil, ErrUnableToReadQueryTokenSecret
	}
	settings.QueryTokenSecret = []byte(queryTokenSecret)

	if settings.SqlServerAddress, ok = os.LookupEnv("SQL_SERVER_ADDRESS"); !ok {
		return nil, ErrUnableToReadDbAddress
	}

	if settings.SqlServerDatabaseName, ok = os.LookupEnv("SQL_SERVER_DATABASE_NAME"); !ok {
		return nil, ErrUnableToReadDbName
	}

	if !settings.IsRunningLocally {
		if settings.StandardAppUmi, ok = os.LookupEnv("STANDARD_APP_UMI"); !ok {
			return nil, ErrUnableToReadStandardAppUmi
		}

		if settings.PrivilegedAppUmi, ok = os.LookupEnv("PRIVILEGED_APP_UMI"); !ok {
			return nil, ErrUnableToReadPrivilegedAppUmi
		}
	}

	if settings.UserPortalClientId, ok = os.LookupEnv("USER_PORTAL_CLIENT_ID"); !ok {
		return nil, ErrUnableToReadUserPortalClientId
	}

	if settings.UserPortalClientSecret, ok = os.LookupEnv("USER_PORTAL_CLIENT_SECRET"); !ok {
		return nil, ErrUnableToReadUserPortalClientSecret
	}

	if settings.UserPortalIssuerUrl, ok = os.LookupEnv("USER_PORTAL_ISSUER_URL"); !ok {
		return nil, ErrUnableToReadUserPortalIssuerUrl
	}

	return &settings, nil
}

func parseDotEnv(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer func() {
		err = file.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error closing dotenv file: %s", err.Error())
		}
	}()

	s := bufio.NewScanner(file)
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		words := strings.SplitN(line, "=", 2)
		if len(words) != 2 {
			return ErrInvalidDotenvFile
		}

		key := strings.Trim(words[0], " ")
		value := strings.Trim(words[1], " ")

		err := os.Setenv(key, value)
		if err != nil {
			return err
		}
	}

	return s.Err()
}
