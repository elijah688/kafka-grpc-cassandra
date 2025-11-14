package main

import (
	"context"
	"dash/internal/db"
	transactionsv1 "dash/internal/gen/transactions/v1"
	"dash/internal/gen/transactions/v1/transactionsv1connect"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
)

type TransactionServer struct {
	db *db.DB
}

func (ts *TransactionServer) GetTotalsByAccounts(
	ctx context.Context,
	req *transactionsv1.GetTotalsByAccountsRequest,
) (*transactionsv1.GetTotalsByAccountsResponse, error) {
	dbRes, err := ts.db.GetTotalsForAccounts(req.AccountIds)
	if err != nil {
		return nil, err
	}

	return &transactionsv1.GetTotalsByAccountsResponse{Totals: dbRes}, nil
}

func main() {

	db := db.NewCassandraDB([]string{"127.0.0.1"}, "transactions_keyspace")
	defer db.Close()

	ts := &TransactionServer{db}

	mux := http.NewServeMux()
	path, handler := transactionsv1connect.NewTransactionServiceHandler(
		ts,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, handler)
	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      "localhost:8080",
		Handler:   mux,
		Protocols: p,
	}
	s.ListenAndServe()
}
