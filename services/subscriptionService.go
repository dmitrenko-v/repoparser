package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"repoparser/data"
	"repoparser/domain"
)

type SubscriptionService interface {
	Subscribe(ctx context.Context, subscriptionRequestModel *domain.SubscriptionRequestModel) error
}

type subscriptionService struct {
	subscriptionRepo data.SubscriptionRepository
	githubRepoRepo   data.GithubRepoRepository
	githubApiService GithubApiService
}

func NewSubscriptionService(
	subscriptionRepo data.SubscriptionRepository,
	githubRepoRepo data.GithubRepoRepository,
	githubApiService GithubApiService) SubscriptionService {
	return &subscriptionService{
		subscriptionRepo: subscriptionRepo,
		githubRepoRepo:   githubRepoRepo,
		githubApiService: githubApiService,
	}
}

func (service *subscriptionService) Subscribe(ctx context.Context, subscriptionRequestModel *domain.SubscriptionRequestModel) error {
	subscribtionExists, err := service.subscriptionRepo.SubscriptionExists(ctx, subscriptionRequestModel.Email, subscriptionRequestModel.Repo)
	if err != nil {
		return err
	}

	if subscribtionExists {
		return domain.NewDomainError(domain.SubscribtionExistsError, "This email is already subscribed to this repo")
	}

	githubRepoExists, err := service.githubRepoRepo.GithubRepoExists(ctx, subscriptionRequestModel.Repo)
	if err != nil {
		return err
	}

	latestReleaseTag := ""
	if !githubRepoExists {
		latestReleaseTag, err = service.githubApiService.GetLatestReleaseTag(ctx, subscriptionRequestModel.Repo)
		if err != nil {
			return err
		}
	}

	confirmationToken, err := generateConfirmationToken()
	if err != nil {
		return err
	}

	err = service.subscriptionRepo.AddSubscription(ctx, subscriptionRequestModel.Email, confirmationToken, subscriptionRequestModel.Repo, latestReleaseTag)
	if err != nil {
		return err
	}

	return nil
}

func generateConfirmationToken() (token string, err error) {
	bytes := make([]byte, 64)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("Error when generating confirmation token")
	}

	return hex.EncodeToString(bytes), nil
}
