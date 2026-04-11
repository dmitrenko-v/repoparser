package data

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type GithubRepoRepository interface {
	GithubRepoExists(ctx context.Context, repoIdentifier string) (exists bool, err error)
}

type githubRepoRepository struct {
	db *pgxpool.Pool
}

func NewGithubReporistory(db *pgxpool.Pool) GithubRepoRepository {
	return &githubRepoRepository{db: db}
}

func (repo *githubRepoRepository) GithubRepoExists(ctx context.Context, repoIdentifier string) (exists bool, err error) {
	row := repo.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM github_repo WHERE repo_identifier = $1)", repoIdentifier)
	err = row.Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("error occured while checking github repo existnese: %w", err)
	}

	return exists, nil
}
