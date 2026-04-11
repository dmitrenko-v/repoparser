package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"repoparser/domain"
)

var githubApiToken = os.Getenv("GITHUB_API_TOKEN")

type GithubApiService interface {
	GetLatestReleaseTag(ctx context.Context, repo string) (tag string, err error)
}

func (service *githubApiService) GetLatestReleaseTag(ctx context.Context, repo string) (tag string, err error) {
	req, err := buildGithubApiHttpRequest(ctx, "GET", fmt.Sprintf("/repos/%s/tags?per_page=1", repo), nil)
	if err != nil {
		return "", err
	}

	resp, err := service.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("Failed to make http request to get repo releases: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return "", domain.NewDomainError(domain.GithubRepoDoesNotExist, "This github repo does not exist")
	} else if resp.StatusCode == http.StatusTooManyRequests {
		// TODO: handle later
		return "", nil
	} else if resp.StatusCode != http.StatusOK {
		dump, err := httputil.DumpResponse(resp, true)
		if err != nil {
			return "", fmt.Errorf("Failed to dump error resposne from github api: %w", err)
		}

		return "", fmt.Errorf("Unexpected error response from github api: %s", dump)
	}

	dump, _ := httputil.DumpResponse(resp, true)
	fmt.Printf("%s", dump)

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("Error reading github response body into memory: %w", err)
	}

	var releases []githubRelease
	err = json.Unmarshal(respBody, &releases)
	if err != nil {
		return "", fmt.Errorf("Error unmarshalling releases: %w", err)
	}

	if len(releases) == 0 {
		return "", nil
	}

	return releases[0].Tag, nil
}

func buildGithubApiHttpRequest(ctx context.Context, method string, path string, body io.Reader) (req *http.Request, err error) {
	const (
		githubApiBaseUrl           = "https://api.github.com"
		githubApiAcceptHeaderValue = "application/vnd.github+json"
		githubApiVersionHeader     = "X-GitHub-Api-Version"
		githubApiVersion           = "2026-03-10"
	)

	req, err = http.NewRequestWithContext(ctx, method, fmt.Sprintf("%s%s", githubApiBaseUrl, path), body)
	if err != nil {
		return nil, fmt.Errorf("Error occured while building http request for github api: %w", err)
	}

	req.Header.Add(githubApiVersionHeader, githubApiVersion)
	req.Header.Add("Accept", githubApiAcceptHeaderValue)
	if len(githubApiToken) != 0 {
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", githubApiToken))
	}

	return req, nil
}

type githubApiService struct {
	httpClient *http.Client
}

func NewGithubApiService() GithubApiService {
	return &githubApiService{httpClient: http.DefaultClient}
}

type githubRelease struct {
	Tag string `json:"name"`
}

func (service *githubApiService) isGithubApiLocked() {

}
