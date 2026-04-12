package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"repoparser/domain"
	"repoparser/services"
	"strings"
	"time"
)

type subscribeRequestBody struct {
	Email string `json:"email"`
	Repo  string `json:"repo"`
}

type restHandler func(w http.ResponseWriter, r *http.Request) error

func restHandlerWrapper(handler restHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err != nil {
			var domainError *domain.DomainError
			if errors.As(err, &domainError) {
				http.Error(w, domainError.Message, mapDomainErrorToHttpError(domainError.ErrorType))
				return
			}

			log.Println("Unexpected error: ", err.Error())
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func MakeSubscriptionRestHandler(subscriptionService services.SubscriptionService) http.HandlerFunc {
	return restHandlerWrapper(func(w http.ResponseWriter, r *http.Request) error {
		bodyDecoder := json.NewDecoder(r.Body)

		var req subscribeRequestBody
		err := bodyDecoder.Decode(&req)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return nil
		}

		subscriptionReqModel := domain.SubscriptionRequestModel{
			Email: strings.TrimSpace(req.Email),
			Repo:  strings.TrimSpace(req.Repo),
		}

		err = subscriptionReqModel.Validate()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return nil
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err = subscriptionService.Subscribe(ctx, &subscriptionReqModel)

		if err != nil {
			return err
		}

		return nil
	})
}

func MakeConfirmSubscriptionRestHandler(subscriptionService services.SubscriptionService) http.HandlerFunc {
	return restHandlerWrapper(func(w http.ResponseWriter, r *http.Request) error {
		token := strings.TrimPrefix(r.URL.Path, "/confirm/")

		if len(token) == 0 {
			http.Error(w, "Invalid token", http.StatusBadRequest)
			return nil
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := subscriptionService.ConfirmSubscription(ctx, token)

		if err != nil {
			return err
		}

		return nil
	})
}

func MakeUnsubscribeRestHandler(subscriptionService services.SubscriptionService) http.HandlerFunc {
	return restHandlerWrapper(func(w http.ResponseWriter, r *http.Request) error {
		token := strings.TrimPrefix(r.URL.Path, "/unsubscribe/")

		if len(token) == 0 {
			http.Error(w, "Invalid token", http.StatusBadRequest)
			return nil
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		err := subscriptionService.Unsubscribe(ctx, token)

		if err != nil {
			return err
		}

		return nil
	})
}

func MakeGetSubscriptionsHandler(subscriptionService services.SubscriptionService) http.HandlerFunc {
	return restHandlerWrapper(func(w http.ResponseWriter, r *http.Request) error {
		email := r.URL.Query().Get("email")
		if !domain.IsValidEmail(email) {
			http.Error(w, "Invalid email", http.StatusBadRequest)
			return nil
		}

		subscriptions, err := subscriptionService.GetSubscriptions(r.Context(), email)
		if err != nil {
			return err
		}

		w.Header().Set("Content-Type", "application/json")

		encoder := json.NewEncoder(w)

		err = encoder.Encode(subscriptions)
		if err != nil {
			return err
		}

		return nil
	})
}

func mapDomainErrorToHttpError(domainErrType domain.ErrorType) int {
	switch domainErrType {
	case domain.SubscribtionExistsError:
		return http.StatusConflict
	case domain.GithubRepoDoesNotExistError, domain.TokenNotFoundError:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
