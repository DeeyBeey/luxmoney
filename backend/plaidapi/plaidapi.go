// Package plaidapi wraps the Plaid SDK for the rest of the backend.
package plaidapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	plaid "github.com/plaid/plaid-go/v51"
	"github.com/plaid/plaid-go/v51/client"
	"github.com/plaid/plaid-go/v51/option"
)

// Client is the backend's handle to Plaid. Create one with New and share it.
type Client struct {
	sdk *client.Client
}

// New builds a Client for the given Plaid environment ("sandbox" or "production").
func New(clientID, secret, env string) *Client {
	// http.Client's zero value has no timeout, so a hung call to Plaid
	// would block the request forever. Cap every Plaid call instead.
	httpClient := &http.Client{Timeout: 15 * time.Second}

	return &Client{
		sdk: client.NewClient(
			option.WithClientID(new(clientID)),
			option.WithSecret(secret),
			option.WithBaseURL(baseURL(env)),
			option.WithHTTPClient(httpClient),
		),
	}
}

// sandboxInstitutionID is "First Platypus Bank", Plaid's fake test bank.
const sandboxInstitutionID = "ins_109508"

// CreateSandboxPublicToken asks Plaid's sandbox for a public token for its
// test bank, skipping the Link UI. It only works against sandbox.
func (c *Client) CreateSandboxPublicToken(ctx context.Context) (string, error) {
	resp, err := c.sdk.Sandbox.CreatePublicToken(ctx, &plaid.SandboxPublicTokenCreateRequest{
		InstitutionID:   sandboxInstitutionID,
		InitialProducts: []plaid.Products{plaid.ProductsTransactions},
	})
	if err != nil {
		return "", fmt.Errorf("sandbox public token: %w", err)
	}
	return resp.PublicToken, nil
}

// ownerUserID is Plaid's ID for the person linking banks. The app has one
// user, so it's a fixed value. Plaid says not to put personal info here.
const ownerUserID = "luxmoney-owner"

// CreateLinkToken asks Plaid for a short-lived token the app uses to open
// the Plaid Link UI.
func (c *Client) CreateLinkToken(ctx context.Context) (string, error) {
	resp, err := c.sdk.Link.CreateToken(ctx, &plaid.LinkTokenCreateRequest{
		ClientName:   "LuxMoney",
		Language:     "en",
		CountryCodes: []plaid.CountryCode{plaid.CountryCodeUs},
		User:         &plaid.LinkTokenCreateRequestUser{ClientUserID: ownerUserID},
		Products:     []plaid.Products{plaid.ProductsTransactions},
	})
	if err != nil {
		return "", fmt.Errorf("create link token: %w", err)
	}
	return resp.LinkToken, nil
}

// Item is one linked bank login. AccessToken is secret and never leaves the backend.
type Item struct {
	AccessToken string
	ItemID      string
}

// ExchangePublicToken trades a one-time public token for the Item's
// permanent access token and ID. Store the result: it can't be fetched again.
func (c *Client) ExchangePublicToken(ctx context.Context, publicToken string) (Item, error) {
	resp, err := c.sdk.Item.ExchangePublicToken(ctx, &plaid.ItemPublicTokenExchangeRequest{
		PublicToken: publicToken,
	})
	if err != nil {
		return Item{}, fmt.Errorf("exchange public token: %w", err)
	}
	return Item{AccessToken: resp.AccessToken, ItemID: resp.ItemID}, nil
}

// Account is one account inside an Item, with only the fields we keep.
// Money is a string like "23631.9805" so no float leaves this package.
type Account struct {
	AccountID        string
	Name             string
	Mask             *string
	Type             string
	Subtype          *string
	CurrentBalance   *string
	AvailableBalance *string
	CreditLimit      *string
	APY              *string // percent: "1.85" means 1.85%
	Currency         *string
}

// GetAccounts lists the accounts in an Item, with the balances Plaid last
// cached (not a live refresh: that's GetBalance, which Plaid bills per call).
func (c *Client) GetAccounts(ctx context.Context, accessToken string) ([]Account, error) {
	resp, err := c.sdk.Accounts.Get(ctx, &plaid.AccountsGetRequest{
		AccessToken: accessToken,
	})
	if err != nil {
		return nil, fmt.Errorf("get accounts: %w", err)
	}

	accounts := make([]Account, 0, len(resp.Accounts))
	for _, plaidAccount := range resp.Accounts {
		account := Account{
			AccountID: plaidAccount.AccountID,
			Name:      plaidAccount.Name,
			Mask:      plaidAccount.Mask,
			Type:      string(plaidAccount.Type),
			APY:       numberToString(plaidAccount.Apy),
		}
		if plaidAccount.Subtype != nil {
			account.Subtype = new(string(*plaidAccount.Subtype))
		}
		if balances := plaidAccount.Balances; balances != nil {
			account.CurrentBalance = numberToString(balances.Current)
			account.AvailableBalance = numberToString(balances.Available)
			account.CreditLimit = numberToString(balances.Limit)
			account.Currency = balances.IsoCurrencyCode
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

// numberToString turns one of Plaid's numbers into an exact string, keeping
// nil as nil. 'f' with precision -1 gives the shortest string that reads
// back as the same number, so 23631.9805 stays "23631.9805".
func numberToString(number *float64) *string {
	if number == nil {
		return nil
	}
	return new(strconv.FormatFloat(*number, 'f', -1, 64))
}

// baseURL maps PLAID_ENV to Plaid's API host.
// loadConfig already rejected anything other than these two values.
func baseURL(env string) string {
	if env == "production" {
		return plaid.Environments.Production
	}
	return plaid.Environments.Sandbox
}
