package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"loyaltyhub/internal/blockchain"
	"loyaltyhub/internal/store"
)

type Worker struct {
	store *store.Store
	chain blockchain.Client
	log   *slog.Logger
}

func New(repository *store.Store, chain blockchain.Client, log *slog.Logger) *Worker {
	return &Worker{store: repository, chain: chain, log: log}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for range 10 {
				worked, err := w.runOne(ctx)
				if err != nil {
					w.log.Error("blockchain worker", "error", err)
				}
				if !worked {
					break
				}
			}
		}
	}
}

func (w *Worker) runOne(ctx context.Context) (bool, error) {
	op, err := w.store.NextOperation(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	chainOp := blockchain.Operation{ID: op.ID, Kind: op.Kind, UserID: op.UserID, PartnerID: op.PartnerID, AmountLT: op.AmountLT, AmountRUB: op.AmountRUB}
	if op.Status == "queued" {
		tx, err := w.chain.Submit(ctx, chainOp)
		if err != nil {
			if op.Attempts >= 2 {
				return true, w.store.FailOperation(ctx, op, err.Error())
			}
			return true, w.store.RetryLater(ctx, op.ID, err.Error())
		}
		if tx.Status == "failed" {
			return true, w.store.FailOperation(ctx, op, tx.Error)
		}
		return true, w.store.MarkSubmitted(ctx, op.ID, tx.Hash)
	}
	tx, err := w.chain.Status(ctx, op.TxHash)
	if err != nil {
		if op.Attempts >= 3 {
			return true, w.store.FailOperation(ctx, op, err.Error())
		}
		return true, w.store.RetryLater(ctx, op.ID, err.Error())
	}
	switch tx.Status {
	case "pending":
		return true, w.store.Reschedule(ctx, op.ID)
	case "confirmed":
		balance, err := w.chain.BalanceOf(ctx, op.UserID)
		if err != nil {
			return true, w.store.RetryLater(ctx, op.ID, "read confirmed blockchain balance: "+err.Error())
		}
		return true, w.store.ConfirmOperation(ctx, op, balance)
	case "failed":
		return true, w.store.FailOperation(ctx, op, tx.Error)
	default:
		return true, w.store.FailOperation(ctx, op, "unknown blockchain transaction status")
	}
}
