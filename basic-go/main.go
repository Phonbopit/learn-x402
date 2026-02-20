package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	x402 "github.com/coinbase/x402/go"
	x402http "github.com/coinbase/x402/go/http"
	ginmw "github.com/coinbase/x402/go/http/gin"
	evm "github.com/coinbase/x402/go/mechanisms/evm/exact/server"
	ginfw "github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	DefaultPort = "4900"
)

func main() {
	godotenv.Load()

	evmAddress := os.Getenv("EVM_PAYEE_ADDRESS")
	if evmAddress == "" {
		fmt.Println("❌ EVM_PAYEE_ADDRESS environment variable is required")
		os.Exit(1)
	}

	facilitatorURL := os.Getenv("FACILITATOR_URL")
	if facilitatorURL == "" {
		fmt.Println("❌ FACILITATOR_URL environment variable is required")
		fmt.Println("   Example: https://x402.org/facilitator")
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}

	// Network configuration - Base Sepolia testnet
	evmNetwork := x402.Network("eip155:84532")
	coinGeckoClient := &http.Client{Timeout: 5 * time.Second}

	fmt.Printf("🚀 Starting Gin x402 server...\n")
	fmt.Printf("   EVM Payee address: %s\n", evmAddress)
	fmt.Printf("   EVM Network: %s\n", evmNetwork)
	fmt.Printf("   Facilitator: %s\n", facilitatorURL)

	r := ginfw.Default()

	// Create HTTP facilitator client
	facilitatorClient := x402http.NewHTTPFacilitatorClient(&x402http.FacilitatorConfig{
		URL: facilitatorURL,
	})

	/**
	 * Configure x402 payment middleware
	 *
	 * This middleware protects specific routes with payment requirements.
	 * When a client accesses a protected route without payment, they receive
	 * a 402 Payment Required response with payment details.
	 */
	routes := x402http.RoutesConfig{
		"GET /crypto/price": {
			Accepts: x402http.PaymentOptions{
				{
					Scheme:  "exact",
					Price:   "$0.001",
					Network: evmNetwork,
					PayTo:   evmAddress,
				},
			},
			Description: "Get crypto price for a symbol",
			MimeType:    "application/json",
		},
	}

	// Apply x402 payment middleware
	r.Use(ginmw.X402Payment(ginmw.Config{
		Routes:      routes,
		Facilitator: facilitatorClient,
		Schemes: []ginmw.SchemeConfig{
			{Network: evmNetwork, Server: evm.NewExactEvmScheme()},
		},
		Timeout: 30 * time.Second,
	}))

	/**
	 * Protected endpoint - requires $0.001 USDC payment
	 *
	 * Clients must provide a valid x402 payment to access this endpoint.
	 * The payment is verified and settled before the endpoint handler runs.
	 */
	r.GET("/crypto/price", func(c *ginfw.Context) {
		symbol := strings.ToLower(strings.TrimSpace(c.DefaultQuery("symbol", "bitcoin")))
		vsCurrency := strings.ToLower(strings.TrimSpace(c.DefaultQuery("vs_currency", "usd")))

		if symbol == "" || vsCurrency == "" {
			c.JSON(http.StatusBadRequest, ginfw.H{
				"error": "symbol and vs_currency are required",
			})
			return
		}

		upstreamURL := fmt.Sprintf(
			"https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=%s",
			url.QueryEscape(symbol),
			url.QueryEscape(vsCurrency),
		)

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, upstreamURL, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ginfw.H{"error": "failed to build upstream request"})
			return
		}

		resp, err := coinGeckoClient.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, ginfw.H{
				"error":   "upstream request error",
				"details": err.Error(),
			})
			return
		}

		var upstream map[string]map[string]float64
		if err := json.NewDecoder(resp.Body).Decode(&upstream); err != nil {
			c.JSON(http.StatusInternalServerError, ginfw.H{"error": "failed to decode upstream response"})
			return
		}

		symbolData, found := upstream[symbol]
		if !found {
			c.JSON(http.StatusNotFound, ginfw.H{"error": "symbol not found"})
			return
		}

		price, found := symbolData[vsCurrency]
		if !found {
			c.JSON(http.StatusNotFound, ginfw.H{"error": "currency not found for symbol"})
			return
		}

		c.JSON(http.StatusOK, ginfw.H{
			"symbol":     symbol,
			"vsCurrency": vsCurrency,
			"price":      price,
			"source":     "CoinGecko",
			"timestamp":  time.Now().Format(time.RFC3339),
		})
	})

	/**
	 * Health check endpoint - no payment required
	 *
	 * This endpoint is not protected by x402 middleware.
	 */
	r.GET("/health", func(c *ginfw.Context) {
		c.JSON(http.StatusOK, ginfw.H{
			"status":  "ok",
			"version": "1.0.0",
		})
	})

	fmt.Printf("   Server listening on http://localhost:%s\n\n", port)

	if err := r.Run(":" + port); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		os.Exit(1)
	}
}
