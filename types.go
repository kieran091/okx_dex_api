package okx_dex_api

import (
	"encoding/json"
	"fmt"
)

type BaseResponse[T any] struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func (r *BaseResponse[T]) DecodeData() (T, error) {
	if r.Data == nil {
		var zero T
		return zero, nil
	}

	var result T
	if err := json.Unmarshal(r.Data, &result); err != nil {
		var zero T
		return zero, fmt.Errorf("failed to decode data: %w", err)
	}

	return result, nil
}

// ApproveTransactionRequest represents a request to approve a token transaction.
type ApproveTransactionRequest struct {
	ChainIndex           string `json:"chainIndex"`
	TokenContractAddress string `json:"tokenContractAddress"`
	ApproveAmount        string `json:"approveAmount"`
}

// ApproveTransactionResponse represents the response from approving a token transaction.
type ApproveTransactionResponse struct {
	Data               string `json:"data"`
	DexContractAddress string `json:"dexContractAddress"`
	GasLimit           string `json:"gasLimit"`
	GasPrice           string `json:"gasPrice"`
}

// QuoteRequest represents a request for a token swap quote.
type QuoteRequest struct {
	ChainIndex                      string `json:"chainIndex"`
	Amount                          string `json:"amount"`
	SwapMode                        string `json:"swapMode"`
	FromTokenAddress                string `json:"fromTokenAddress"`
	ToTokenAddress                  string `json:"toTokenAddress"`
	DexIds                          string `json:"dexIds"`
	DirectRoute                     bool   `json:"directRoute"`
	PriceImpactProtectionPercentage string `json:"priceImpactProtectionPercentage"`
	FeePercent                      string `json:"feePercent"`
}

// QuoteResponse represents the response from a token swap quote request.
type QuoteResponse struct {
	ChainIndex    string `json:"chainIndex"`
	ContextSlot   int    `json:"contextSlot"`
	DexRouterList []struct {
		DexProtocol struct {
			DexName string `json:"dexName"`
			Percent string `json:"percent"`
		} `json:"dexProtocol"`
		FromToken struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"fromToken"`
		FromTokenIndex string `json:"fromTokenIndex"`
		ToToken        struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"toToken"`
		ToTokenIndex string `json:"toTokenIndex"`
	} `json:"dexRouterList"`
	EstimateGasFee string `json:"estimateGasFee"`
	FromToken      struct {
		Decimal              string `json:"decimal"`
		IsHoneyPot           bool   `json:"isHoneyPot"`
		TaxRate              string `json:"taxRate"`
		TokenContractAddress string `json:"tokenContractAddress"`
		TokenSymbol          string `json:"tokenSymbol"`
		TokenUnitPrice       string `json:"tokenUnitPrice"`
	} `json:"fromToken"`
	FromTokenAmount    string `json:"fromTokenAmount"`
	PriceImpactPercent string `json:"priceImpactPercent"`
	Router             string `json:"router"`
	SwapMode           string `json:"swapMode"`
	ToToken            struct {
		Decimal              string `json:"decimal"`
		IsHoneyPot           bool   `json:"isHoneyPot"`
		TaxRate              string `json:"taxRate"`
		TokenContractAddress string `json:"tokenContractAddress"`
		TokenSymbol          string `json:"tokenSymbol"`
		TokenUnitPrice       string `json:"tokenUnitPrice"`
	} `json:"toToken"`
	ToTokenAmount string `json:"toTokenAmount"`
	TradeFee      string `json:"tradeFee"`
}

// SwapRequest represents a request to perform a token swap.
type SwapRequest struct {
	ChainIndex                      string `json:"chainIndex"`
	Amount                          string `json:"amount"`
	SwapMode                        string `json:"swapMode"`
	FromTokenAddress                string `json:"fromTokenAddress"`
	ToTokenAddress                  string `json:"toTokenAddress"`
	SlippagePercent                 string `json:"slippagePercent"`
	UserWalletAddress               string `json:"userWalletAddress"`
	SwapReceiverAddress             string `json:"swapReceiverAddress"`
	FeePercent                      string `json:"feePercent"`
	FromTokenReferrerWalletAddress  string `json:"fromTokenReferrerWalletAddress"`
	ToTokenReferrerWalletAddress    string `json:"toTokenReferrerWalletAddress"`
	PositiveSlippagePercent         string `json:"positiveSlippagePercent"`
	PositiveSlippageFeeAddress      string `json:"positiveSlippageFeeAddress"`
	Gaslimit                        string `json:"gaslimit"`
	GasLevel                        string `json:"gasLevel"`
	DexIds                          string `json:"dexIds"`
	DirectRoute                     bool   `json:"directRoute"`
	CallDataMemo                    string `json:"callDataMemo"`
	ComputeUnitPrice                string `json:"computeUnitPrice"`
	ComputeUnitLimit                string `json:"computeUnitLimit"`
	Tips                            string `json:"tips"`
	ExcludeDexIds                   string `json:"excludeDexIds"`
	DisableRFQ                      string `json:"disableRFQ"`
	PriceImpactProtectionPercentage string `json:"priceImpactProtectionPercentage"`
	AutoSlippage                    bool   `json:"autoSlippage"`
	MaxAutoSlippage                 string `json:"maxAutoSlippage"`
}

// SwapResponse represents the response from performing a token swap.
type SwapResponse struct {
	RouterResult struct {
		ChainIndex    string `json:"chainIndex"`
		ContextSlot   int    `json:"contextSlot"`
		DexRouterList []struct {
			DexProtocol struct {
				DexName string `json:"dexName"`
				Percent string `json:"percent"`
			} `json:"dexProtocol"`
			FromToken struct {
				Decimal              string `json:"decimal"`
				IsHoneyPot           bool   `json:"isHoneyPot"`
				TaxRate              string `json:"taxRate"`
				TokenContractAddress string `json:"tokenContractAddress"`
				TokenSymbol          string `json:"tokenSymbol"`
				TokenUnitPrice       string `json:"tokenUnitPrice"`
			} `json:"fromToken"`
			FromTokenIndex string `json:"fromTokenIndex"`
			ToToken        struct {
				Decimal              string `json:"decimal"`
				IsHoneyPot           bool   `json:"isHoneyPot"`
				TaxRate              string `json:"taxRate"`
				TokenContractAddress string `json:"tokenContractAddress"`
				TokenSymbol          string `json:"tokenSymbol"`
				TokenUnitPrice       string `json:"tokenUnitPrice"`
			} `json:"toToken"`
			ToTokenIndex string `json:"toTokenIndex"`
		} `json:"dexRouterList"`
		EstimateGasFee string `json:"estimateGasFee"`
		FromToken      struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"fromToken"`
		FromTokenAmount    string `json:"fromTokenAmount"`
		PriceImpactPercent string `json:"priceImpactPercent"`
		Router             string `json:"router"`
		SwapMode           string `json:"swapMode"`
		ToToken            struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"toToken"`
		ToTokenAmount string `json:"toTokenAmount"`
		TradeFee      string `json:"tradeFee"`
	} `json:"routerResult"`
	Tx struct {
		Data                 string   `json:"data"`
		From                 string   `json:"from"`
		Gas                  string   `json:"gas"`
		GasPrice             string   `json:"gasPrice"`
		MaxPriorityFeePerGas string   `json:"maxPriorityFeePerGas"`
		MaxSpendAmount       string   `json:"maxSpendAmount"`
		MinReceiveAmount     string   `json:"minReceiveAmount"`
		SignatureData        []string `json:"signatureData"`
		SlippagePercent      string   `json:"slippagePercent"`
		To                   string   `json:"to"`
		Value                string   `json:"value"`
	} `json:"tx"`
}

// SwapInstructionRequest represents a request to get solana swap instructions.
type SwapInstructionRequest struct {
	ChainIndex                      string `json:"chainIndex"`
	Amount                          string `json:"amount"`
	FromTokenAddress                string `json:"fromTokenAddress"`
	ToTokenAddress                  string `json:"toTokenAddress"`
	SlippagePercent                 string `json:"slippagePercent"`
	AutoSlippage                    bool   `json:"autoSlippage"`
	MaxAutoSlippage                 string `json:"maxAutoSlippage"`
	UserWalletAddress               string `json:"userWalletAddress"`
	SwapReceiverAddress             string `json:"swapReceiverAddress"`
	FeePercent                      string `json:"feePercent"`
	FromTokenReferrerWalletAddress  string `json:"fromTokenReferrerWalletAddress"`
	ToTokenReferrerWalletAddress    string `json:"toTokenReferrerWalletAddress"`
	PositiveSlippagePercent         string `json:"positiveSlippagePercent"`
	PositiveSlippageFeeAddress      string `json:"positiveSlippageFeeAddress"`
	DexIds                          string `json:"dexIds"`
	ExcludeDexIds                   string `json:"excludeDexIds"`
	DisableRFQ                      string `json:"disableRFQ"`
	DirectRoute                     bool   `json:"directRoute"`
	PriceImpactProtectionPercentage string `json:"priceImpactProtectionPercentage"`
	ComputeUnitPrice                string `json:"computeUnitPrice"`
	ComputeUnitLimit                string `json:"computeUnitLimit"`
}

// SwapInstructionResponse represents the response containing solana swap instructions.
type SwapInstructionResponse struct {
	AddressLookupTableAccount []string `json:"addressLookupTableAccount"`
	InstructionLists          []struct {
		Data     string `json:"data"`
		Accounts []struct {
			IsSigner   bool   `json:"isSigner"`
			IsWritable bool   `json:"isWritable"`
			Pubkey     string `json:"pubkey"`
		} `json:"accounts"`
		ProgramId string `json:"programId"`
	} `json:"instructionLists"`
	RouterResult struct {
		ChainIndex    string `json:"chainIndex"`
		ContextSlot   int    `json:"contextSlot"`
		DexRouterList []struct {
			DexProtocol struct {
				DexName string `json:"dexName"`
				Percent string `json:"percent"`
			} `json:"dexProtocol"`
			FromToken struct {
				Decimal              string `json:"decimal"`
				IsHoneyPot           bool   `json:"isHoneyPot"`
				TaxRate              string `json:"taxRate"`
				TokenContractAddress string `json:"tokenContractAddress"`
				TokenSymbol          string `json:"tokenSymbol"`
				TokenUnitPrice       string `json:"tokenUnitPrice"`
			} `json:"fromToken"`
			FromTokenIndex string `json:"fromTokenIndex"`
			ToToken        struct {
				Decimal              string `json:"decimal"`
				IsHoneyPot           bool   `json:"isHoneyPot"`
				TaxRate              string `json:"taxRate"`
				TokenContractAddress string `json:"tokenContractAddress"`
				TokenSymbol          string `json:"tokenSymbol"`
				TokenUnitPrice       string `json:"tokenUnitPrice"`
			} `json:"toToken"`
			ToTokenIndex string `json:"toTokenIndex"`
		} `json:"dexRouterList"`
		EstimateGasFee string `json:"estimateGasFee"`
		FromToken      struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"fromToken"`
		FromTokenAmount    string `json:"fromTokenAmount"`
		PriceImpactPercent string `json:"priceImpactPercent"`
		Router             string `json:"router"`
		SwapMode           string `json:"swapMode"`
		ToToken            struct {
			Decimal              string `json:"decimal"`
			IsHoneyPot           bool   `json:"isHoneyPot"`
			TaxRate              string `json:"taxRate"`
			TokenContractAddress string `json:"tokenContractAddress"`
			TokenSymbol          string `json:"tokenSymbol"`
			TokenUnitPrice       string `json:"tokenUnitPrice"`
		} `json:"toToken"`
		ToTokenAmount string `json:"toTokenAmount"`
		TradeFee      string `json:"tradeFee"`
	} `json:"routerResult"`
	Tx struct {
		From             string `json:"from"`
		MinReceiveAmount string `json:"minReceiveAmount"`
		SlippagePercent  string `json:"slippagePercent"`
		To               string `json:"to"`
	} `json:"tx"`
}

// GasPriceRequest represents a request to get the current gas price for a specific chain.
type GasPriceRequest struct {
	ChainIndex string `json:"chainIndex"`
}

// GasPriceResponse represents the response containing gas price information.
type GasPriceResponse struct {
	Normal          string `json:"normal"`
	Min             string `json:"min"`
	Max             string `json:"max"`
	SupportEip1559  bool   `json:"supportEip1559"`
	Eip1559Protocol struct {
		SuggestBaseFee     string `json:"suggestBaseFee"`
		BaseFee            string `json:"baseFee"`
		ProposePriorityFee string `json:"proposePriorityFee"`
		SafePriorityFee    string `json:"safePriorityFee"`
		FastPriorityFee    string `json:"fastPriorityFee"`
	} `json:"eip1559Protocol"`
	PriorityFee struct {
		ProposePriorityFee string `json:"proposePriorityFee"`
		SafePriorityFee    string `json:"safePriorityFee"`
		FastPriorityFee    string `json:"fastPriorityFee"`
		ExtremePriorityFee string `json:"extremePriorityFee"`
	} `json:"priorityFee"`
}

// CurrentPriceRequest represents a request to get the current price of a token on a specific chain.
type CurrentPriceRequest struct {
	ChainIndex           string `json:"chainIndex"`
	TokenContractAddress string `json:"tokenContractAddress"`
}

// CurrentPriceResponse represents the response containing the current price of a token.
type CurrentPriceResponse struct {
	ChainIndex           string `json:"chainIndex"`
	TokenContractAddress string `json:"tokenContractAddress"`
	Time                 string `json:"time"`
	Price                string `json:"price"`
}

// AllTokenBalanceByAddressRequest represents a request to get all token balances for a specific address.
type AllTokenBalanceByAddressRequest struct {
	Address          string `json:"address"`
	Chains           string `json:"chains"`
	ExcludeRiskToken string `json:"excludeRiskToken"`
}

// AllTokenBalanceByAddressResponse represents the response containing all token balances for a specific address.
type AllTokenBalanceByAddressResponse struct {
	TokenAssets []struct {
		ChainIndex           string `json:"chainIndex"`
		TokenContractAddress string `json:"tokenContractAddress"`
		Symbol               string `json:"symbol"`
		Balance              string `json:"balance"`
		TokenPrice           string `json:"tokenPrice"`
		IsRiskToken          bool   `json:"isRiskToken"`
		RawBalance           string `json:"rawBalance"`
		Address              string `json:"address"`
	} `json:"tokenAssets"`
}

// TokenBalanceByAddressRequest represents a request to get specific token balances for a specific address.
type TokenBalanceByAddressRequest struct {
	Address                string `json:"address"`
	TokenContractAddresses []struct {
		ChainIndex           string `json:"chainIndex"`
		TokenContractAddress string `json:"tokenContractAddress"`
	} `json:"tokenContractAddresses"`
	ExcludeRiskToken string `json:"excludeRiskToken"`
}

// TokenBalanceByAddressResponse represents the response containing specific token balances for a specific address.
type TokenBalanceByAddressResponse struct {
	TokenAssets []struct {
		ChainIndex           string `json:"chainIndex"`
		TokenContractAddress string `json:"tokenContractAddress"`
		Symbol               string `json:"symbol"`
		Balance              string `json:"balance"`
		TokenPrice           string `json:"tokenPrice"`
		IsRiskToken          bool   `json:"isRiskToken"`
		RawBalance           string `json:"rawBalance"`
		Address              string `json:"address"`
	} `json:"tokenAssets"`
}
