package services

import (
	"context"
	"errors"
	"repoparser/domain"
	"testing"
)

type mockSusbcriptionRepo struct{}

const (
	existingSubscirpitionEmail = "email@email.com"
	existingSubscriptionRepo   = "owner/repo"
	existingInDbRepo           = "existing/repo"
	notExistingInGithubRepo    = "notexisting/repo"
	repoWithoutReleases        = "noreleases/repo"
	mockTag                    = "v1.0.0"
)

func (mockRepo *mockSusbcriptionRepo) SubscriptionExists(ctx context.Context, email string, githubRepo string) (exists bool, err error) {

	if email == existingSubscirpitionEmail && githubRepo == existingSubscriptionRepo {
		return true, nil
	}

	return false, nil
}

func (mockRepo *mockSusbcriptionRepo) AddSubscription(ctx context.Context, email string, subscriberToken string, githubRepo string, githubRepoLastSeenTag string) error {
	return nil
}

type mockGithubRepoRepo struct{}

func (mockRepo *mockGithubRepoRepo) GithubRepoExists(ctx context.Context, repoIdentifier string) (exists bool, err error) {
	if repoIdentifier == existingInDbRepo {
		return true, nil
	}

	return false, nil
}

type mockGithubApiService struct{}

func (service *mockGithubApiService) GetLatestReleaseTag(ctx context.Context, repo string) (tag string, err error) {
	if repo == notExistingInGithubRepo {
		return "", domain.NewDomainError(domain.GithubRepoDoesNotExist, "This github repo does not exist")
	}

	if repo == repoWithoutReleases {
		return "", nil
	}

	return mockTag, nil
}

func NewMockSubscriptionService() SubscriptionService {
	return NewSubscriptionService(&mockSusbcriptionRepo{}, &mockGithubRepoRepo{}, &mockGithubApiService{})
}

func TestSubscribeSubscriptionExists(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: existingSubscirpitionEmail, Repo: existingSubscriptionRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.SubscribtionExistsError {
		t.Errorf("Expcted subscription exists error, got: %v", err)
	}
}
