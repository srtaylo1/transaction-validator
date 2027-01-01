package transaction

type Transaction struct {
	TransactionId string `json:"transaction_id"`
	AccountId     string `json:"account_id"`
	Amount        int    `json:"amount"`
	Currency      string `json:"currency"`
	Type          string `json:"type"`
	Timestamp     string `json:"timestamp"`
	Description   string `json:"description,omitempty"`
}
