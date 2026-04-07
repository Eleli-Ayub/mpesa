package mpesa

import (
	"log"

	"github.com/eleli-ayub/mpesa/handlers"
	"github.com/eleli-ayub/mpesa/types"
)

func LogMain(message string) {
	log.Printf("Welcome to the package: %v", message)
}

type client struct {
	config types.Config
}

func New(config types.Config) *client {
	return &client{config: config}

}

func (c *client) StkPush(details types.PushDetails) (*types.StkResponse, error) {
	resp, err := handlers.StkPushHandler(c.config, details)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	return resp, nil
}
