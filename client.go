package okx_dex_api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	APIKey     string
	Secret     string
	Passphrase string
	BaseURL    string
	Timeout    time.Duration
	ProxyURL   string
}

type Client struct {
	config Config
	client *http.Client
}

func NewClient(c Config) (*Client, error) {
	if c.Timeout <= 0 {
		c.Timeout = 30 * time.Second
	}

	client := &http.Client{
		Timeout: c.Timeout,
	}
	if c.ProxyURL != "" {
		proxyURL, err := url.Parse(c.ProxyURL)
		if err != nil {
			return nil, err
		}
		client.Transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
	}
	return &Client{
		config: c,
		client: client,
	}, nil
}

func (c *Client) getBaseHeaders(method string, endpoint string, body []byte) map[string]string {
	timestamp := time.Now().UTC().Format(time.RFC3339)
	var headers = make(map[string]string)

	headers["OK-ACCESS-KEY"] = c.config.APIKey
	headers["OK-ACCESS-TIMESTAMP"] = timestamp
	headers["OK-ACCESS-PASSPHRASE"] = c.config.Passphrase

	sb := strings.Builder{}
	sb.WriteString(timestamp)
	sb.WriteString(method)
	sb.WriteString(strings.TrimPrefix(endpoint, c.config.BaseURL))
	if body != nil {
		sb.Write(body)
	}

	h := hmac.New(sha256.New, []byte(c.config.Secret))
	h.Write([]byte(sb.String()))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	headers["OK-ACCESS-SIGN"] = signature

	return headers
}

func (c *Client) ApproveTransaction(req *ApproveTransactionRequest) (*ApproveTransactionResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointApproveTransaction, req.ToMap())
	result, err := get[[]*ApproveTransactionResponse](c, endpoint)
	if err != nil {
		return nil, err
	}
	return result[0], nil
}

func (c *Client) Quote(req *QuoteRequest) (*QuoteResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointQuote, req.ToMap())
	result, err := get[[]*QuoteResponse](c, endpoint)
	if err != nil {
		return nil, err
	}
	return result[0], nil
}

func (c *Client) Swap(req *SwapRequest) (*SwapResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointSwap, req.ToMap())
	result, err := get[[]*SwapResponse](c, endpoint)
	if err != nil {
		return nil, err
	}
	return result[0], nil
}

func (c *Client) SwapInstruction(req *SwapInstructionRequest) (*SwapInstructionResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointSwapInstruction, req.ToMap())
	return get[*SwapInstructionResponse](c, endpoint)
}

func (c *Client) GasPrice(req *GasPriceRequest) (*GasPriceResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointGasPrice, req.ToMap())
	result, err := get[[]*GasPriceResponse](c, endpoint)
	if err != nil {
		return nil, err
	}
	return result[0], nil
}

func (c *Client) CurrentPrice(req []*CurrentPriceRequest) ([]*CurrentPriceResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointCurrentPrice, nil)
	return post[[]*CurrentPriceResponse](c, endpoint, req)
}

func (c *Client) AllTokenBalanceByAddress(req *AllTokenBalanceByAddressRequest) ([]*AllTokenBalanceByAddressResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointAllTokenBalanceByAddress, req.ToMap())
	return get[[]*AllTokenBalanceByAddressResponse](c, endpoint)
}

func (c *Client) TokenBalanceByAddress(req *TokenBalanceByAddressRequest) ([]*TokenBalanceByAddressResponse, error) {
	endpoint := parseEndpoint(c.config.BaseURL, EndpointTokenBalanceByAddress, nil)
	return post[[]*TokenBalanceByAddressResponse](c, endpoint, req)
}
