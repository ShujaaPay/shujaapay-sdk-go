package shujaapay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"io"
)

type Client struct {
	ApiKey  string
	BaseUrl string
}

func NewClient(apiKey string) *Client {
	return &Client{
		ApiKey:  apiKey,
		BaseUrl: "https://api.shujaapay.me/api/b2b",
	}
}

func (c *Client) post(path string, payload interface{}) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s", c.BaseUrl, path)
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.ApiKey))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(respBody, &result)
	return result, err
}

func (c *Client) CreateCheckoutSession(amount float64, currency, customerEmail, redirectUrl string) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"amount":        amount,
		"currency":      currency,
		"customerEmail": customerEmail,
		"redirectUrl":   redirectUrl,
	}
	return c.post("/checkouts", payload)
}

func (c *Client) CreateLedgerAccount(customerId, customerName, currency string) (map[string]interface{}, error) {
	payload := map[string]string{
		"customerId":   customerId,
		"customerName": customerName,
		"currency":     currency,
	}
	return c.post("/ledger/accounts", payload)
}

func (c *Client) TransferLedgerFunds(debitAccountId, creditAccountId string, amount float64) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"debitAccountId":  debitAccountId,
		"creditAccountId": creditAccountId,
		"amount":          amount,
	}
	return c.post("/ledger/transfers", payload)
}

func (c *Client) RegisterPaymentPointer(customerId, customerName, currency string) (map[string]interface{}, error) {
	payload := map[string]string{
		"customerId":   customerId,
		"customerName": customerName,
		"currency":     currency,
	}
	return c.post("/ilp/pointers", payload)
}

func (c *Client) CreateCryptoWallet(customerId, customerName, blockchain string) (map[string]interface{}, error) {
	payload := map[string]string{
		"customerId":   customerId,
		"customerName": customerName,
		"blockchain":   blockchain,
	}
	return c.post("/crypto/wallets", payload)
}

func (c *Client) ExecuteStkPushToCrypto(phoneNumber string, amountKes float64, destinationCryptoWalletId string) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"phoneNumber":               phoneNumber,
		"amountKes":                 amountKes,
		"destinationCryptoWalletId": destinationCryptoWalletId,
	}
	return c.post("/hybrid/cash-in", payload)
}
