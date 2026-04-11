package data

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository interface {
	SubscriptionExists(ctx context.Context, email string, githubRepo string) (exists bool, err error)
	AddSubscription(ctx context.Context, email string, subscriberToken string, githubRepo string, githubRepoLastSeenTag string) error
}

type subscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepo(db *pgxpool.Pool) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (repo *subscriptionRepository) SubscriptionExists(ctx context.Context, email string, githubRepo string) (exists bool, err error) {
	row := repo.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM subscription 
								  WHERE subscriber_id = (SELECT id FROM subscriber WHERE email = $1)
								  AND github_repo_id = (SELECT id FROM github_repo WHERE repo_identifier = $2))`, email, githubRepo)
	err = row.Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("error occured while checking if subscription exists: %w", err)
	}

	return exists, nil
}

func (repo *subscriptionRepository) AddSubscription(ctx context.Context, email string, subscriberToken string, githubRepo string, githubRepoLastSeenTag string) error {
	tx, err := repo.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("failed to start db transaction for adding subscription")
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != sql.ErrTxDone {
			log.Println("error while rolling back transaction: ", err)
		}
	}()

	insertSusbcriberQuery := `
	WITH existing AS (
		SELECT id, email, token
		FROM subscriber
		WHERE email = $1
	),
	new AS (
		INSERT into subscriber (email, token)
		SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM existing)
		RETURNING id
	)
	SELECT id
	FROM existing
	UNION ALL
	select id
	FROM new
	`
	subscriberRow := tx.QueryRow(ctx, insertSusbcriberQuery, email, subscriberToken)

	var subsciberId int
	err = subscriberRow.Scan(&subsciberId)
	if err != nil {
		return fmt.Errorf("failed to insert subscriber: %w", err)
	}

	insertGithubRepoQuery := `
	WITH existing AS (
		SELECT id
		FROM github_repo
		WHERE repo_identifier = $1
	),
	new AS (
		INSERT into github_repo (repo_identifier, last_seen_tag)
		SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM existing)
		RETURNING id
	)
	SELECT id
	FROM existing
	UNION ALL
	select id
	FROM new
	`
	githubRepoRow := tx.QueryRow(ctx, insertGithubRepoQuery, githubRepo, githubRepoLastSeenTag)

	var githubRepoId int
	err = githubRepoRow.Scan(&githubRepoId)
	if err != nil {
		return fmt.Errorf("failed to insert github repo: %w", err)
	}

	insertSubscriptionQuery := `
 	INSERT INTO subscription(github_repo_id, subscriber_id)
	VALUES ($1, $2)
	`

	_, err = tx.Exec(ctx, insertSubscriptionQuery, githubRepoId, subsciberId)
	if err != nil {
		return fmt.Errorf("error inserting subscription: %w ", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error commiting add subscription transaction")
	}

	return nil
}
