package types

type PushDetails struct {
	Number string
	Amount int
}

type Config struct {
	Consumerkey    string
	ConsumerSecret string
	ShortCode      string
	PassKey        string
	CallBackURL    string
}

type StkRequest struct {
	BusinessShortCode string
	Password          string
	Timestamp         string
	TransactionType   string
	Amount            string
	PartyA            string
	PartyB            string
	PhoneNumber       string
	CallBackURL       string
	AccountReference  string
	TransactionDesc   string
}

type StkResponse struct {
	MerchantRequestID   string
	CheckoutRequestID   string
	ResponseCode        string
	ResponseDescription string
	CustomerMessage     string
}
