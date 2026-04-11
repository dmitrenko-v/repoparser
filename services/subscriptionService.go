package services

import (
	"context"
	"math/rand"
	"repoparser/data"
	"repoparser/domain"
)

type SubscriptionService interface {
	Subscribe(ctx context.Context, subscriptionRequestModel *domain.SubscriptionRequestModel) error
}

type subscriptionService struct {
	subscriptionRepo                 data.SubscriptionRepository
	githubRepoRepo                   data.GithubRepoRepository
	githubApiService                 GithubApiService
	subscriptionVerificationNotifier Notifier
}

func NewSubscriptionService(
	subscriptionRepo data.SubscriptionRepository,
	githubRepoRepo data.GithubRepoRepository,
	githubApiService GithubApiService,
	subscriptionVerificationNotifier Notifier) SubscriptionService {
	return &subscriptionService{
		subscriptionRepo:                 subscriptionRepo,
		githubRepoRepo:                   githubRepoRepo,
		githubApiService:                 githubApiService,
		subscriptionVerificationNotifier: subscriptionVerificationNotifier,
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

	confirmationToken := generateConfirmationToken()

	err = service.subscriptionRepo.AddSubscription(ctx, subscriptionRequestModel.Email, confirmationToken, subscriptionRequestModel.Repo, latestReleaseTag)
	if err != nil {
		return err
	}

	return nil
}

func generateConfirmationToken() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const tokenLength = 10
	bytes := make([]byte, tokenLength)
	for i := range bytes {
		bytes[i] = charset[rand.Intn(len(charset))]
	}

	return string(bytes)
}
