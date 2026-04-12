package services

import (
	"context"
	"fmt"
	"log"
	"repoparser/data"
)

type RepoUpdateCheckingService interface {
	SendUpdates(ctx context.Context) error
}

type repoUpdateCheckingService struct {
	subscriptionRepo data.SubscriptionRepository
	notifier         Notifier
	githubApiService GithubApiService
}

func NewRepoUpdateCheckingService(subscriptionRepo data.SubscriptionRepository, notifier Notifier, githubApiService GithubApiService) RepoUpdateCheckingService {
	return &repoUpdateCheckingService{subscriptionRepo: subscriptionRepo, notifier: notifier, githubApiService: githubApiService}
}

func (service *repoUpdateCheckingService) SendUpdates(ctx context.Context) error {
	subscriptions, err := service.subscriptionRepo.GetActiveSubscriptions(ctx)
	if err != nil {
		return err
	}

	for _, sub := range subscriptions {
		latestTag, err := service.githubApiService.GetLatestReleaseTag(ctx, sub.Repo)
		if err != nil {
			log.Printf("\nFailed to get latest tag for repo: %s", sub.Repo)
		}

		if latestTag != sub.LastSeenTag {
			err = service.subscriptionRepo.UpdateLastSeenTag(ctx, sub.Repo, latestTag)
			if err != nil {
				log.Printf("\nFailed to update repo: %s to tag %s in db", sub.Repo, latestTag)
				continue
			}

			notificationMessage := fmt.Sprintf("New release for repo %s. Tag %s", sub.Repo, latestTag)
			err := service.notifier.SendNotificaiton(sub.Email, notificationMessage)
			if err != nil {
				log.Printf("\nFailed to send new release notification. Repo: %s. Tag: %s", sub.Repo, latestTag)
			}
		}
	}

	return nil
}
