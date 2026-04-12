package services

import (
	"context"
	"fmt"
	"math/rand"
	"repoparser/data"
	"repoparser/domain"
)

type SubscriptionService interface {
	Subscribe(ctx context.Context, subscriptionRequestModel *domain.SubscriptionRequestModel) error
	ConfirmSubscription(ctx context.Context, token string) error
	Unsubscribe(ctx context.Context, token string) error
	GetSubscriptions(ctx context.Context, email string) (subscriptions []*domain.SubscriptionModel, err error)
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

	notificationMessage := fmt.Sprintf("Here is your subscription to repo %s confirmation token: %s.\nYou can confirm it using /confirm/{token} endpoint", subscriptionRequestModel.Repo, confirmationToken)
	err = service.subscriptionVerificationNotifier.SendNotificaiton(subscriptionRequestModel.Email, notificationMessage)

	if err != nil {
		// we need to remove subscribtion if email is not sent(user cannot confirm it)
		removeSubErr := service.subscriptionRepo.RemoveSubscription(ctx, confirmationToken)
		if removeSubErr != nil {
			return fmt.Errorf("error removing subscribtion: %w", removeSubErr)
		}

		return fmt.Errorf("error sending verification email")
	}

	return nil
}

func (service *subscriptionService) ConfirmSubscription(ctx context.Context, token string) error {
	err := service.subscriptionRepo.ConfirmSubscription(ctx, token)
	if err != nil {
		return err
	}

	return nil
}

func (service *subscriptionService) Unsubscribe(ctx context.Context, token string) error {
	err := service.subscriptionRepo.RemoveSubscription(ctx, token)
	if err != nil {
		return err
	}

	return nil
}

func (service *subscriptionService) GetSubscriptions(ctx context.Context, email string) (subscriptions []*domain.SubscriptionModel, err error) {
	subscriptions, err = service.subscriptionRepo.GetSubscriptions(ctx, email)
	if err != nil {
		return nil, err
	}

	return subscriptions, nil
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
