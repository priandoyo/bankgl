package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

func registerHandlers(mux *http.ServeMux, bank *Bank) {
	mux.HandleFunc("GET /customers", func(w http.ResponseWriter, r *http.Request) {
		customers, err := bank.ListCustomers(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, customers)
	})

	mux.HandleFunc("GET /balance/{id}", func(w http.ResponseWriter, r *http.Request) {
		balance, err := bank.GetBalance(r.Context(), r.PathValue("id"))
		if err != nil {
			handleBankError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, balance)
	})

	mux.HandleFunc("POST /deposit", func(w http.ResponseWriter, r *http.Request) {
		var req MoneyRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		result, err := bank.Deposit(r.Context(), req.AccountID, req.Amount)
		if err != nil {
			handleBankError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, result)
	})

	mux.HandleFunc("POST /withdraw", func(w http.ResponseWriter, r *http.Request) {
		var req MoneyRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		result, err := bank.Withdraw(r.Context(), req.AccountID, req.Amount)
		if err != nil {
			handleBankError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, result)
	})

	mux.HandleFunc("POST /transfer", func(w http.ResponseWriter, r *http.Request) {
		var req TransferRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		result, err := bank.Transfer(
			r.Context(),
			req.FromAccountID,
			req.ToAccountID,
			req.Amount,
		)
		if err != nil {
			handleBankError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, result)
	})

	mux.HandleFunc("GET /gl/balances", func(w http.ResponseWriter, r *http.Request) {
		result, err := bank.GetGLBalances(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return false
	}

	return true
}

func handleBankError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInsufficient):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrSameAccount):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal banking error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": strings.TrimSpace(message)})
}
