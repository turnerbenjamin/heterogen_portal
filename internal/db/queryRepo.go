package db

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	"github.com/turnerbenjamin/heterogen_portal/internal/db/queries"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type QueryRepo struct {
	db          *Database
	accessLevel resources.TableAccess
}

func BuildQueryRepo(db *Database, accessLevel resources.TableAccess) *QueryRepo {
	return &QueryRepo{
		accessLevel: accessLevel,
		db:          db,
	}
}

func (r *QueryRepo) ExecuteJsonRequest(
	ctx context.Context,
	query querymodel.QueryStatement,
) (result []byte, err error) {
	var rows *sql.Rows = nil

	// Execute as context if repo is used with protected resources
	if r.accessLevel == resources.TableAccessProtected {
		userId, ok := ctx.Value(constants.CtxKeyStringUserId).(string)
		if !ok {
			return nil, fmt.Errorf(
				"%s missing or invalid in context",
				constants.CtxKeyStringUserId,
			)
		}

		rows, err = r.db.QueryContextAsUserWithPositionalArgs(
			ctx,
			userId,
			queries.NewProtectedQueryWithUserContext(query.Statement),
			query.Args...,
		)
	} else {
		// Execute using standard public pool if repo is used for public resources
		rows, err = r.db.QueryContext(
			ctx, queries.PublicQuery(query.Statement),
			query.Args...,
		)
	}
	if err != nil {
		return nil, err
	}

	result, err = parseJson(rows)

	closeErr := rows.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *QueryRepo) ExecuteJsonRequestWithCount(
	ctx context.Context,
	mainQuery querymodel.QueryStatement,
	countQuery querymodel.QueryStatement,
) (result []byte, count *uint64, err error) {

	query := fmt.Sprintf(
		"%s %s",
		mainQuery.Statement,
		countQuery.Statement,
	)

	args := make([]any, 0, len(mainQuery.Args)+len(countQuery.Args))
	args = append(args, mainQuery.Args...)
	args = append(args, countQuery.Args...)

	var rows *sql.Rows = nil

	// Execute as context if repo is used with protected resources
	if r.accessLevel == resources.TableAccessProtected {
		userId, ok := ctx.Value(constants.CtxKeyStringUserId).(string)
		if !ok {
			return nil, nil, fmt.Errorf(
				"%s missing or invalid in context",
				constants.CtxKeyStringUserId,
			)
		}

		rows, err = r.db.QueryContextAsUserWithPositionalArgs(
			ctx,
			userId,
			queries.NewProtectedQueryWithUserContext(query),
			args...,
		)
	} else {
		// Execute using standard public pool if repo is used for public resources
		rows, err = r.db.QueryContext(
			ctx,
			queries.NewPublicQuery(query),
			args...,
		)
	}
	if err != nil {
		return nil, nil, err
	}

	defer func() {
		err = rows.Close()
	}()

	result, err = parseJson(rows)
	if err != nil {
		return nil, nil, err
	}

	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	if !rows.NextResultSet() {
		return nil, nil, fmt.Errorf("unable to access count statement results")
	}

	count, err = parseCount(rows)
	if err != nil {
		return nil, nil, err
	}

	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	if err = rows.Close(); err != nil {
		return nil, nil, err
	}

	return result, count, nil
}

func parseJson(rows *sql.Rows) ([]byte, error) {
	var buf bytes.Buffer
	var rowString string

	for rows.Next() {
		if err := rows.Scan(&rowString); err != nil {
			return nil, err
		}
		// 2. Write the string directly into the byte buffer
		_, err := buf.WriteString(rowString)
		if err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func parseCount(rows *sql.Rows) (*uint64, error) {
	if !rows.Next() {
		return nil, fmt.Errorf("unable to access count result from rows")
	}

	var totalCount uint64
	err := rows.Scan(&totalCount)
	if err != nil {
		return nil, err
	}
	return &totalCount, nil
}
