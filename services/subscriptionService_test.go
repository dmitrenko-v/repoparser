package services

import (
	"context"
	"errors"
	"repoparser/domain"
	"testing"
)

type mockSusbcriptionRepo struct{}

const (
	existingSubscirpitionEmail     = "email@email.com"
	existingSubscriptionRepo       = "owner/repo"
	existingInDbRepo               = "existing/repo"
	notExistingInGithubRepo        = "notexisting/repo"
	repoWithoutReleases            = "noreleases/repo"
	mockTag                        = "v1.0.0"
	mockSucessEmail                = "success@email.com"
	mockSuccessNotExistingInDbRepo = "success/repo"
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

func (mockService *mockGithubApiService) GetLatestReleaseTag(ctx context.Context, repo string) (tag string, err error) {
	if repo == notExistingInGithubRepo {
		return "", domain.NewDomainError(domain.GithubRepoDoesNotExist, "This github repo does not exist")
	}

	if repo == repoWithoutReleases {
		return "", nil
	}

	return mockTag, nil
}

type mockNotifier struct{}

// its important to check that subscribe method errors if confirmation email cannot be sent
// so we need to mock error scenario
const errorRecepient = "errorrecepient@email.com"

func (mockNotifier *mockNotifier) SendNotificaiton(recepient string, notification string) error {
	if recepient == errorRecepient {
		return errors.New("Mock notify error")
	}

	return nil
}

func NewMockSubscriptionService() SubscriptionService {
	return NewSubscriptionService(&mockSusbcriptionRepo{}, &mockGithubRepoRepo{}, &mockGithubApiService{}, &mockNotifier{})
}

func TestSubscribeSubscriptionExists(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: existingSubscirpitionEmail, Repo: existingSubscriptionRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.SubscribtionExistsError {
		t.Errorf("Expected subscription exists error, got: %v", err)
	}
}

func TestSubscribeRepoDoesNotExistOnGithub(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: mockSucessEmail, Repo: notExistingInGithubRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.GithubRepoDoesNotExist {
		t.Errorf("Expected github repo does not exist error, got: %v", err)
	}
}

func TestSubscribeRepoExistsInDb(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: mockSucessEmail, Repo: existingInDbRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestSubscribeGithubRepoNoReleases(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: mockSucessEmail, Repo: repoWithoutReleases}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestSubscribeGithubRepoHasReleases(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: mockSucessEmail, Repo: mockSuccessNotExistingInDbRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}
