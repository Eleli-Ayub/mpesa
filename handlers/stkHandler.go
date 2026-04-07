package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/eleli-ayub/mpesa/services"
	"github.com/eleli-ayub/mpesa/types"
)

func StkPushHandler(config types.Config, pushData types.PushDetails) (*types.StkResponse, error) {
	token, err := services.GetAuth(config.Consumerkey, config.ConsumerSecret)
	if err != nil {
		log.Println(err)
		return &types.StkResponse{}, fmt.Errorf("Could not get Authentication Token")
	}

	timeStamp := services.GetTimeStamp()
	password := services.GetPassword(config.ShortCode, config.PassKey, timeStamp)

	payload := types.StkRequest{
		BusinessShortCode: config.ShortCode,
		Password:          password,
		Timestamp:         timeStamp,
		TransactionType:   "CustomerPayBillOnline",
		Amount:            fmt.Sprint(pushData.Amount),
		PartyA:            pushData.Number,
		PartyB:            config.ShortCode,
		PhoneNumber:       pushData.Number,
		CallBackURL:       config.CallBackURL,
		AccountReference:  "Test Payment", // for testing
		TransactionDesc:   "Test Payment", // for testing
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Println(err)
		return &types.StkResponse{}, fmt.Errorf("Request failed")
	}

	client := &http.Client{}
	req, err := http.NewRequest(http.MethodPost, "https://sandbox.safaricom.co.ke/mpesa/stkpush/v1/processrequest", bytes.NewBuffer([]byte(body)))
	if err != nil {
		log.Println(err)
		return &types.StkResponse{}, fmt.Errorf("Request failed")
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		log.Println(err)
		return &types.StkResponse{}, fmt.Errorf("Request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("Bad Request Status:", resp.StatusCode)
		return &types.StkResponse{}, fmt.Errorf("Request failed")

	}

	var response types.StkResponse
	if err = json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Println(err)
		return &types.StkResponse{}, fmt.Errorf("Request failed")

	}

	return &types.StkResponse{
		MerchantRequestID:   response.MerchantRequestID,
		CheckoutRequestID:   response.CheckoutRequestID,
		ResponseCode:        response.ResponseCode,
		ResponseDescription: response.ResponseDescription,
		CustomerMessage:     response.CustomerMessage,
	}, nil
}
