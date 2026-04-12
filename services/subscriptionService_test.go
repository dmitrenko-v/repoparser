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

	existingInDbRepo        = "existing/repo"
	notExistingInGithubRepo = "notexisting/repo"
	repoWithoutReleases     = "noreleases/repo"

	successTag                 = "v1.0.0"
	successEmail               = "success@email.com"
	successNotExistingInDbRepo = "success/repo"
	successConfirmationToken   = "ABCDEFG"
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

func (mockRepo *mockSusbcriptionRepo) ConfirmSubscription(ctx context.Context, token string) error {
	if token != successConfirmationToken {
		return domain.NewDomainError(domain.TokenNotFoundError, "Token not found")
	}

	return nil
}

func (mockRepo *mockSusbcriptionRepo) RemoveSubscription(ctx context.Context, token string) error {
	if token != successConfirmationToken {
		return domain.NewDomainError(domain.TokenNotFoundError, "Token not found")
	}

	return nil
}

func (repo *mockSusbcriptionRepo) GetSubscriptions(ctx context.Context, email string) (subscriptions []*domain.SubscriptionModel, err error) {
	return []*domain.SubscriptionModel{&domain.SubscriptionModel{}}, nil
}

func (repo *mockSusbcriptionRepo) GetActiveSubscriptions(ctx context.Context) (subscriptions []*domain.SubscriptionModel, err error) {
	return []*domain.SubscriptionModel{&domain.SubscriptionModel{}}, nil
}

func (repo *mockSusbcriptionRepo) UpdateLastSeenTag(ctx context.Context, githubRepo string, newTag string) error {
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
		return "", domain.NewDomainError(domain.GithubRepoDoesNotExistError, "This github repo does not exist")
	}

	if repo == repoWithoutReleases {
		return "", nil
	}

	return successTag, nil
}

type mockNotifier struct{}

func (mockNotifier *mockNotifier) SendNotificaiton(recepient string, notification string) error {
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
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: successEmail, Repo: notExistingInGithubRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.GithubRepoDoesNotExistError {
		t.Errorf("Expected github repo does not exist error, got: %v", err)
	}
}

func TestSubscribeRepoExistsInDb(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: successEmail, Repo: existingInDbRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestSubscribeGithubRepoNoReleases(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: successEmail, Repo: repoWithoutReleases}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestSubscribeGithubRepoHasReleases(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()
	subscribtionReqModel := &domain.SubscriptionRequestModel{Email: successEmail, Repo: successNotExistingInDbRepo}

	err := subscriptionService.Subscribe(context.Background(), subscribtionReqModel)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestConfirmSubscriptionSuccess(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()

	err := subscriptionService.ConfirmSubscription(context.Background(), successConfirmationToken)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestConfirmSubscriptionTokenNotFound(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()

	err := subscriptionService.ConfirmSubscription(context.Background(), "token")

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.TokenNotFoundError {
		t.Errorf("Expected token not found error, got: %v", err)
	}
}

func TestRemoveUnsubscribeSuccess(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()

	err := subscriptionService.Unsubscribe(context.Background(), successConfirmationToken)

	if err != nil {
		t.Errorf("Expected success, got: %v", err)
	}
}

func TestUnsubscribeTokenNotFound(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()

	err := subscriptionService.Unsubscribe(context.Background(), "token")

	var targetErr *domain.DomainError
	if !errors.As(err, &targetErr) || targetErr.ErrorType != domain.TokenNotFoundError {
		t.Errorf("Expected token not found error, got: %v", err)
	}
}

func TestGetSubscriptions(t *testing.T) {
	subscriptionService := NewMockSubscriptionService()

	subscriptions, err := subscriptionService.GetSubscriptions(context.Background(), "email")

	if err != nil || len(subscriptions) != 1 {
		t.Errorf("Expected no error and single subscription returned. Got err %v and length %v", err, len(subscriptions))
	}
}
