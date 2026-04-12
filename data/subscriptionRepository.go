package data

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"repoparser/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository interface {
	SubscriptionExists(ctx context.Context, email string, githubRepo string) (exists bool, err error)
	AddSubscription(ctx context.Context, email string, subscriberToken string, githubRepo string, githubRepoLastSeenTag string) error
	RemoveSubscription(ctx context.Context, token string) error
	ConfirmSubscription(ctx context.Context, token string) error
	GetSubscriptions(ctx context.Context, email string) (subscriptions []*domain.SubscriptionModel, err error)
	GetActiveSubscriptions(ctx context.Context) (subscriptions []*domain.SubscriptionModel, err error)
	UpdateLastSeenTag(ctx context.Context, githubRepo string, newTag string) error
}

type subscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepo(db *pgxpool.Pool) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (repo *subscriptionRepository) SubscriptionExists(ctx context.Context, email string, githubRepo string) (exists bool, err error) {
	const sql = `SELECT EXISTS (SELECT 1 FROM subscription 
								  WHERE subscriber_id = (SELECT id FROM subscriber WHERE email = $1)
								  AND github_repo_id = (SELECT id FROM github_repo WHERE repo_identifier = $2))`

	row := repo.db.QueryRow(ctx, sql, email, githubRepo)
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
		if err := tx.Rollback(ctx); err != nil && err != sql.ErrTxDone && err != pgx.ErrTxClosed {
			log.Println("error while rolling back transaction: ", err)
		}
	}()

	const insertSusbcriberQuery = `
	WITH existing AS (
		SELECT id, email
		FROM subscriber
		WHERE email = $1
	),
	new AS (
		INSERT into subscriber (email)
		SELECT $1
		WHERE NOT EXISTS (SELECT 1 FROM existing)
		RETURNING id
	)
	SELECT id
	FROM existing
	UNION ALL
	select id
	FROM new
	`
	subscriberRow := tx.QueryRow(ctx, insertSusbcriberQuery, email)

	var subsciberId int
	err = subscriberRow.Scan(&subsciberId)
	if err != nil {
		return fmt.Errorf("failed to insert subscriber: %w", err)
	}

	const insertGithubRepoQuery = `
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

	const insertSubscriptionQuery = `
 	INSERT INTO subscription(github_repo_id, subscriber_id, confirmation_token, confirmed)
	VALUES ($1, $2, $3, false)
	`

	_, err = tx.Exec(ctx, insertSubscriptionQuery, githubRepoId, subsciberId, subscriberToken)
	if err != nil {
		return fmt.Errorf("error inserting subscription: %w ", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error commiting add subscription transaction")
	}

	return nil
}

func (repo *subscriptionRepository) ConfirmSubscription(ctx context.Context, token string) error {
	const sql = "UPDATE subscription SET confirmed = true WHERE confirmation_token = $1"
	cmdTag, err := repo.db.Exec(ctx, sql, token)
	if err != nil {
		return fmt.Errorf("error when deleting subscription: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return domain.NewDomainError(domain.TokenNotFoundError, "Token not found")
	}

	return nil
}

func (repo *subscriptionRepository) RemoveSubscription(ctx context.Context, token string) error {
	const sql = "DELETE FROM subscription WHERE confirmation_token = $1"
	cmdTag, err := repo.db.Exec(ctx, sql, token)
	if err != nil {
		return fmt.Errorf("error when deleting subscription: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return domain.NewDomainError(domain.TokenNotFoundError, "Token not found")
	}

	return nil
}

func (repo *subscriptionRepository) GetSubscriptions(ctx context.Context, email string) (subscriptions []*domain.SubscriptionModel, err error) {
	const sql = `SELECT sub.email, gr.repo_identifier AS repo, s.confirmed, gr.last_seen_tag FROM subscription s
	 JOIN subscriber sub ON sub.id = s.subscriber_id
	 JOIN github_repo gr ON gr.id = s.github_repo_id
	 WHERE sub.email = $1`

	rows, err := repo.db.Query(ctx, sql, email)
	if err != nil {
		return nil, fmt.Errorf("error querying subscriptions: %w", err)
	}

	subscriptions, err = pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.SubscriptionModel])
	if err != nil {
		return nil, fmt.Errorf("error parsing returned subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (repo *subscriptionRepository) GetActiveSubscriptions(ctx context.Context) (subscriptions []*domain.SubscriptionModel, err error) {
	const sql = `SELECT sub.email, gr.repo_identifier AS repo, s.confirmed, gr.last_seen_tag FROM subscription s
	 JOIN subscriber sub ON sub.id = s.subscriber_id
	 JOIN github_repo gr ON gr.id = s.github_repo_id
	 WHERE confirmed = true`

	rows, err := repo.db.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("error querying active subscriptions: %w", err)
	}

	subscriptions, err = pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.SubscriptionModel])
	if err != nil {
		return nil, fmt.Errorf("error parsing returned active subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (repo *subscriptionRepository) UpdateLastSeenTag(ctx context.Context, githubRepo string, newTag string) error {
	const sql = `UPDATE github_repo SET last_seen_tag = $1 WHERE repo_identifier = $2`

	_, err := repo.db.Exec(ctx, sql, newTag, githubRepo)
	if err != nil {
		return fmt.Errorf("failed to update last seen tag on repo: %w", err)
	}

	return nil
}
