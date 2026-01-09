package okx_dex_api

import (
	"fmt"
	"net/url"
	"strings"
)

type Endpoint string

const (
	// EndpointApproveTransaction represents the API endpoint for approving transactions.
	EndpointApproveTransaction Endpoint = "/api/v6/dex/aggregator/approve-transaction"

	// EndpointQuote represents the API endpoint for fetching quotes.
	EndpointQuote Endpoint = "/api/v6/dex/aggregator/quote"

	// EndpointSwap represents the API endpoint for performing swaps.
	EndpointSwap Endpoint = "/api/v6/dex/aggregator/swap"

	// EndpointSwapInstruction represents the API endpoint for fetching solana swap instructions.
	EndpointSwapInstruction = "/api/v6/dex/aggregator/swap-instruction"

	// EndpointGasPrice represents the API endpoint for fetching gas prices.
	EndpointGasPrice Endpoint = "/api/v6/dex/pre-transaction/gas-price"

	// EndpointCurrentPrice represents the API endpoint for fetching current prices.
	EndpointCurrentPrice Endpoint = "/api/v6/dex/index/current-price"

	// EndpointAllTokenBalanceByAddress represents the API endpoint for fetching all token balances by address.
	EndpointAllTokenBalanceByAddress Endpoint = "/api/v6/dex/balance/all-token-balances-by-address"

	// EndpointTokenBalanceByAddress represents the API endpoint for fetching token balance by address.
	EndpointTokenBalanceByAddress Endpoint = "/api/v6/dex/balance/token-balances-by-address"
)

func parseEndpoint(host string, endpoint Endpoint, params map[string]any) string {
	sb := strings.Builder{}
	host = strings.TrimSuffix(host, "/")
	sb.WriteString(host)
	if !strings.HasPrefix(string(endpoint), "/") {
		sb.WriteString("/")
	}
	sb.WriteString(string(endpoint))

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, fmt.Sprintf("%v", v))
		}

		sb.WriteString("?")
		sb.WriteString(values.Encode())
	}

	return sb.String()
}
