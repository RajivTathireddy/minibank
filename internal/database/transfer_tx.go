package database

import (
	"context"

	"github.com/google/uuid"
)

// TransferTxParams contains the input parameters of the transfer transaction
type TransferTxParams struct {
	ID            uuid.UUID `json:"id"`
	FromAccountID uuid.UUID `json:"from_account_id"`
	ToAccountID   uuid.UUID `json:"to_account_id"`
	Amount        int64     `json:"amount"`
}

// TransferTxResult is the result of the transfer transaction
type TransferTxResult struct {
	Transfer Transfer `json:"transfer"`
}

// TransferTx performs a money transfer from one account to the other.
// It creates the transfer, add account entries, and update accounts' balance within a database transaction
func (store *Store) TransferTx(ctx context.Context, arg TransferTxParams) (TransferTxResult, error) {
	var result TransferTxResult

	err := store.execTx(ctx, func(q *Queries) error {
		var err error

		result.Transfer, err = q.CreateTransfer(ctx, CreateTransferParams{
			ID: arg.ID,
			FromAccID: arg.FromAccountID,
			ToAccID:   arg.ToAccountID,
			Amount:    arg.Amount,
		})
		if err != nil {
			return err
		}

		_, err = q.CreateEntry(ctx, CreateEntryParams{
			ID: uuid.New(),
			AccountID: arg.FromAccountID,
			Amount:    -arg.Amount,
		})
		if err != nil {
			return err
		}

		_, err = q.CreateEntry(ctx, CreateEntryParams{
			ID: uuid.New(),
			AccountID: arg.ToAccountID,
			Amount:    arg.Amount,
		})
		if err != nil {
			return err
		}

		if arg.FromAccountID.String() < arg.ToAccountID.String() {
			_, err = q.UpdateAccountBalance(ctx, UpdateAccountBalanceParams{
				ID:      arg.FromAccountID,
				Balance: -arg.Amount,
			})
			_, err = q.UpdateAccountBalance(ctx, UpdateAccountBalanceParams{
				ID:      arg.ToAccountID,
				Balance: arg.Amount,
			})
		} else {
			_, err = q.UpdateAccountBalance(ctx, UpdateAccountBalanceParams{
				ID:      arg.ToAccountID,
				Balance: arg.Amount,
			})
			_, err = q.UpdateAccountBalance(ctx, UpdateAccountBalanceParams{
				ID:      arg.FromAccountID,
				Balance: -arg.Amount,
			})
		}

		return err
	})

	return result, err
}
