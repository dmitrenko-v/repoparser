package transport

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"repoparser/domain"
	"repoparser/services"
	"strings"
)

type subscribeRequestBody struct {
	Email string `json:"email"`
	Repo  string `json:"repo"`
}

func MakeSubscriptionHttpHandler(subscriptionService services.SubscriptionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bodyDecoder := json.NewDecoder(r.Body)

		var req subscribeRequestBody
		err := bodyDecoder.Decode(&req)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		subscriptionReqModel := domain.SubscriptionRequestModel{
			Email: strings.TrimSpace(req.Email),
			Repo:  strings.TrimSpace(req.Repo),
		}

		err = subscriptionReqModel.Validate()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = subscriptionService.Subscribe(r.Context(), &subscriptionReqModel)
		if err != nil {
			var domainError *domain.DomainError
			if errors.As(err, &domainError) {
				http.Error(w, domainError.Message, mapDomainErrorToHttpError(domainError.ErrorType))
			} else {
				log.Println("Unexpected error: ", err.Error())
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}
	}
}

func mapDomainErrorToHttpError(domainErrType domain.ErrorType) int {
	switch domainErrType {
	case domain.SubscribtionExistsError:
		return http.StatusBadRequest
	case domain.GithubRepoDoesNotExist:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
