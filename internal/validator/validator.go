package validator

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/srtaylo1/transaction-validator/internal/transaction"
)

type ValidationError struct {
	FieldName    string `json:"field"`
	ErrorMessage string `json:"message"`
}

var currencyMap = []string{
	"USD",
	"GBP",
	"EUR",
	"CAD",
	"JPY",
}

var transactionType = []string{
	"debit",
	"credit",
}

func isTimestampValidate(timestamp string) bool {
	_, err := time.Parse(time.RFC3339, timestamp)
	return err == nil
}

func Validate(transaction transaction.Transaction) (isValid bool, error []ValidationError) {
	var errs []ValidationError
	if transaction.TransactionId == "" || strings.ContainsFunc(transaction.TransactionId, unicode.IsSpace) {
		errs = append(errs, ValidationError{"transaction_id", "Field is required"})
	}

	if transaction.AccountId == "" || strings.ContainsFunc(transaction.AccountId, unicode.IsSpace) {
		errs = append(errs, ValidationError{"account_id", "Field is required"})
	}

	if transaction.Amount < 1 {
		errs = append(errs, ValidationError{"amount", "Amount must be greater than zero"})
	}

	if !slices.Contains(currencyMap, transaction.Currency) {
		errs = append(errs, ValidationError{"currency", "Unsupported Currency"})
	}

	if !slices.Contains(transactionType, transaction.Type) {
		errs = append(errs, ValidationError{"type", "Unsupported Transaction Type"})
	}

	// if !isTimestampValidate(transaction.Timestamp) {
	// 	errs = append(errs, ValidationError{"Timestamp", "Timestamp is not in supported format"})
	// }

	if len(errs) == 0 {
		return true, nil
	}

	return false, errs
}
