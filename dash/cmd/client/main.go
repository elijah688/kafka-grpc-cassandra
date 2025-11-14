package main

import (
	"context"
	transactionsv1 "dash/internal/gen/transactions/v1"
	"dash/internal/gen/transactions/v1/transactionsv1connect"
	"fmt"
	"log"
	"net/http"
)

func main() {
	client := transactionsv1connect.NewTransactionServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
	)

	res, err := client.GetTotalsByAccounts(
		context.Background(),
		&transactionsv1.GetTotalsByAccountsRequest{AccountIds: []string{

			// "f47ac10b-58cc-4372-a567-0e02b2c3d479",
			"550e8400-e29b-41d4-a716-446655440000",
			// "6fa459ea-ee8a-3ca4-894e-db77e160355e",
			// "123e4567-e89b-12d3-a456-426614174000",
			// "9b2d7f9c-0a8c-4b0c-bef6-8b5b3d2b2f4a",
			// "c56a4180-65aa-42ec-a945-5fd21dec0538",
			// "1c6b147b-3d8f-4a0f-85b2-dc3a7e1c8f3d",
			// "7d444840-9dc0-11d1-b245-5ffdce74fad2",
			// "e02fd0e4-00fd-090A-ca30-0d00a0038ba0",
			// "16fd2706-8baf-433b-82eb-8c7fada847da",
		}},
	)
	if err != nil {
		log.Println(err)
		return
	}

	for k, v := range res.Totals {
		fmt.Println(k, v)
	}
}
