package okx_dex_api

import (
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func createClient() *Client {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}
	c := Config{
		APIKey:     os.Getenv("OKX_API_KEY"),
		Secret:     os.Getenv("OKX_SECRET_KEY"),
		Passphrase: os.Getenv("OKX_PASSPHRASE"),
		BaseURL:    "https://web3.okx.com",
		Timeout:    30 * time.Second,
		ProxyURL:   "http://127.0.0.1:7897",
	}

	client, err := NewClient(c)
	if err != nil {
		panic(err)
	}

	return client
}

func TestClient_ApproveTransaction(t *testing.T) {
	client := createClient()

	approveTransactionRequest := &ApproveTransactionRequest{
		ChainIndex:           "143",
		TokenContractAddress: "0x754704Bc059F8C67012fEd69BC8A327a5aafb603",
		ApproveAmount:        "115792089237316195423570985008687907853269984665640564039457584007913129639935",
	}

	approveTransactionResponse, err := client.ApproveTransaction(approveTransactionRequest)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("ApproveTransactionResponse: %+v", approveTransactionResponse)
}

func TestClient_Quote(t *testing.T) {
	client := createClient()

	quoteRequest := &QuoteRequest{
		ChainIndex:                      "143",
		Amount:                          "30000000000000000000",
		SwapMode:                        "exactIn",
		FromTokenAddress:                "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		ToTokenAddress:                  "0x754704Bc059F8C67012fEd69BC8A327a5aafb603",
		DexIds:                          "",
		DirectRoute:                     false,
		PriceImpactProtectionPercentage: "",
		FeePercent:                      "",
	}
	quote, err := client.Quote(quoteRequest)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Quote: %+v", quote)
}

func TestClient_Swap(t *testing.T) {
	client := createClient()

	swapRequest := &SwapRequest{
		ChainIndex:                      "501",
		Amount:                          "1000000",
		SwapMode:                        "exactIn",
		FromTokenAddress:                "11111111111111111111111111111111",
		ToTokenAddress:                  "USD1ttGY1N17NEEHLmELoaybftRBUSErhqYiQzvEmuB",
		SlippagePercent:                 "1",
		UserWalletAddress:               "FJaYEDnQoVSxVmuBX5T2FhoBaqrGnfSQ1P4RU17MFMMa",
		SwapReceiverAddress:             "FJaYEDnQoVSxVmuBX5T2FhoBaqrGnfSQ1P4RU17MFMMa",
		FeePercent:                      "",
		FromTokenReferrerWalletAddress:  "",
		ToTokenReferrerWalletAddress:    "",
		PositiveSlippagePercent:         "",
		PositiveSlippageFeeAddress:      "",
		Gaslimit:                        "",
		GasLevel:                        "",
		DexIds:                          "",
		DirectRoute:                     false,
		CallDataMemo:                    "",
		ComputeUnitPrice:                "",
		ComputeUnitLimit:                "",
		Tips:                            "",
		ExcludeDexIds:                   "",
		DisableRFQ:                      "",
		PriceImpactProtectionPercentage: "",
		AutoSlippage:                    false,
		MaxAutoSlippage:                 "",
	}
	swap, err := client.Swap(swapRequest)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Swap: %+v", swap)
}

func TestClient_AllTokenBalanceByAddress(t *testing.T) {
	client := createClient()

	allTokenBalanceByAddressRequest := &AllTokenBalanceByAddressRequest{
		Address:          "0xF292825F025c57D9AD90F15263735B06C2630867",
		Chains:           "1,56,143,8453",
		ExcludeRiskToken: "0",
	}

	allTokenBalanceByAddressResponse, err := client.AllTokenBalanceByAddress(allTokenBalanceByAddressRequest)
	if err != nil {
		t.Fatal(err)
	}

	for i, balance := range allTokenBalanceByAddressResponse {
		for j, asset := range balance.TokenAssets {
			t.Logf("AllTokenBalanceByAddressResponse[[%d][%d]]: %+v", i, j, asset)
		}
	}
}

func TestClient_CurrentPrice(t *testing.T) {
	client := createClient()

	currentPriceRequest := []*CurrentPriceRequest{
		{
			ChainIndex:           "1",
			TokenContractAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		},
		{
			ChainIndex:           "56",
			TokenContractAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		},
		{
			ChainIndex:           "143",
			TokenContractAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		},
		{
			ChainIndex:           "8453",
			TokenContractAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		},
	}
	currentPriceResponse, err := client.CurrentPrice(currentPriceRequest)
	if err != nil {
		t.Fatal(err)
	}

	for i, price := range currentPriceResponse {
		t.Logf("CurrentPriceResponse[%d]: %+v", i, price)
	}
}

func TestClient_GasPrice(t *testing.T) {
	client := createClient()

	gasPriceRequest := &GasPriceRequest{ChainIndex: "143"}
	gasPriceResponse, err := client.GasPrice(gasPriceRequest)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("GasPriceResponse: %+v", gasPriceResponse)
}
