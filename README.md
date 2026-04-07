# Golang Mpesa Library

## Get Started

1. Add the module to your project

``` bash
$ go get github.com/eleli-ayub/mpesa
```

## STK push Example

```
package main

import (
	"fmt"
	"log"
	"os"

	mpesatypes "github.com/eleli-ayub/mpesa/types"

	"github.com/eleli-ayub/mpesa"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg := mpesatypes.Config{
		Consumerkey:    os.Getenv("CONSUMER_KEY"),
		ConsumerSecret: os.Getenv("CONSUMER_SECRET"),
		ShortCode:      os.Getenv("BUSINESS_SHORT_CODE"),
		PassKey:        os.Getenv("PASS_KEY"),
		CallBackURL:    os.Getenv("CALL_BACK_URL"),
	}

	client := mpesa.New(cfg)

	resp, err := client.StkPush(mpesatypes.PushDetails{
		Number: "254794510826",
		Amount: 1,
	})

	if err != nil {
		log.Panic(err)
	}

	// do anything with response
	fmt.Printf("%+v", resp)
}

```
