package services

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   string `json:"expires_in"`
}

func GetAuth(consumerKey string, ConsumerSecret string) (string, error) {
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, "https://sandbox.safaricom.co.ke/oauth/v1/generate?grant_type=client_credentials", nil)
	if err != nil {
		return "", fmt.Errorf("Could not get Authentication Token")
	}

	req.SetBasicAuth(consumerKey, ConsumerSecret)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Could not get Authentication Token")
	}
	defer resp.Body.Close()
	var response TokenResponse
	if err = json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("could not get token")
	}

	return response.AccessToken, nil

}
