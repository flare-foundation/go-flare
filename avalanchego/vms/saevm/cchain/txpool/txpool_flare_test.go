// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package txpool

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/ava-labs/libevm/libevm"
	"github.com/stretchr/testify/require"

	"github.com/ava-labs/avalanchego/snow/snowtest"
	"github.com/ava-labs/avalanchego/utils/crypto/secp256k1"
	"github.com/ava-labs/avalanchego/utils/logging"
	"github.com/ava-labs/avalanchego/utils/logging/loggingtest"
	"github.com/ava-labs/avalanchego/vms/components/gas"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/cchaintest"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/tx"
)

// newSUTWithMinPrice is [newSUT] for a pool constructed by [NewWithMinPrice].
func newSUTWithMinPrice(tb testing.TB, state libevm.StateReader, minPrice MinPrice) (context.Context, *SUT) {
	tb.Helper()

	backend := newBackend(state)
	snowCtx := snowtest.Context(tb, snowtest.CChainID)
	log := loggingtest.New(tb, logging.Debug)
	snowCtx.Log = log
	pool, err := NewWithMinPrice(
		snowCtx,
		cchaintest.ChainConfig(),
		NewPending(),
		backend,
		maxSize,
		minPrice,
	)
	require.NoError(tb, err, "NewWithMinPrice()")
	tb.Cleanup(pool.Close)
	return log.CancelOnError(tb.Context()), &SUT{
		Txpool:  pool,
		backend: backend,
	}
}

// feeCapOf returns the gas price that t pays.
func feeCapOf(tb testing.TB, t *tx.Tx) gas.Price {
	tb.Helper()

	op, err := t.AsOp(snowtest.AVAXAssetID)
	require.NoErrorf(tb, err, "%T.AsOp()", t)
	require.Truef(tb, op.GasFeeCap.IsUint64(), "fee cap %s overflows uint64", op.GasFeeCap.Dec())
	return gas.Price(op.GasFeeCap.Uint64())
}

func fixedMinPrice(p gas.Price) MinPrice {
	return func() gas.Price { return p }
}

// TestAddFeeCapBelowMinPrice asserts that a pool with a minimum price refuses
// transactions that pay less per unit of gas, in particular an export whose
// outputs equal its inputs (FV-0013).
func TestAddFeeCapBelowMinPrice(t *testing.T) {
	var (
		alice = newKey(t)
		keys  = []*secp256k1.PrivateKey{alice}

		// [newExport] exports 1 nAVAX, so an input of 1 nAVAX burns nothing.
		free         = newExport(t, keys, withAmount(1))
		freeUnsigned = newExport(t, keys, withAmount(1), withCredentials(nil))
		paying       = newExport(t, keys, withAmount(100))
	)
	require.Zero(t, feeCapOf(t, free), "fee cap of an export that burns nothing")
	payingFeeCap := feeCapOf(t, paying)
	require.Greater(t, payingFeeCap, gas.Price(1), "fee cap of an export that burns 99 nAVAX")

	// Control: without a minimum price nothing else stops the free export. If
	// this fails, upstream has added its own check and Flare's can go.
	t.Run("upstream_pool_admits_export_that_burns_nothing", func(t *testing.T) {
		ctx, sut := newSUT(t, newState(t, alice))
		require.NoErrorf(t, sut.Add(free), "%T.Add()", sut.Txpool)
		sut.assertEquals(ctx, t, free)
	})

	tests := []struct {
		name     string
		minPrice gas.Price
		toAdd    *tx.Tx
		wantErr  error
	}{
		{
			name:     "burns_nothing",
			minPrice: 1, // the lowest possible minimum price
			toAdd:    free,
			wantErr:  ErrFeeCapBelowMinPrice,
		},
		{
			// Without credentials [Txpool.Add] fails credential verification,
			// so this error shows the fee cap is checked first.
			name:     "rejected_before_credential_verification",
			minPrice: 1,
			toAdd:    freeUnsigned,
			wantErr:  ErrFeeCapBelowMinPrice,
		},
		{
			name:     "one_below_min_price",
			minPrice: payingFeeCap + 1,
			toAdd:    paying,
			wantErr:  ErrFeeCapBelowMinPrice,
		},
		{
			name:     "at_min_price",
			minPrice: payingFeeCap,
			toAdd:    paying,
		},
		{
			name:     "above_min_price",
			minPrice: 1,
			toAdd:    paying,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, sut := newSUTWithMinPrice(t, newState(t, alice), fixedMinPrice(test.minPrice))

			err := sut.Add(test.toAdd)
			require.ErrorIsf(t, err, test.wantErr, "%T.Add()", sut.Txpool)
			if test.wantErr != nil {
				sut.assertEquals(ctx, t)
				return
			}
			sut.assertEquals(ctx, t, test.toAdd)
		})
	}
}

// TestAddReadsMinPriceOnEveryCall asserts that the pool follows a minimum price
// that changes while it is running.
func TestAddReadsMinPriceOnEveryCall(t *testing.T) {
	var (
		alice    = newKey(t)
		paying   = newExport(t, []*secp256k1.PrivateKey{alice}, withAmount(100))
		feeCap   = feeCapOf(t, paying)
		minPrice atomic.Uint64
	)
	ctx, sut := newSUTWithMinPrice(t, newState(t, alice), func() gas.Price {
		return gas.Price(minPrice.Load())
	})

	minPrice.Store(uint64(feeCap) + 1)
	require.ErrorIsf(t, sut.Add(paying), ErrFeeCapBelowMinPrice, "%T.Add() below the minimum price", sut.Txpool)
	sut.assertEquals(ctx, t)

	minPrice.Store(uint64(feeCap))
	require.NoErrorf(t, sut.Add(paying), "%T.Add() at the minimum price", sut.Txpool)
	sut.assertEquals(ctx, t, paying)
}

func TestNewWithMinPriceRequiresMinPrice(t *testing.T) {
	_, err := NewWithMinPrice(
		snowtest.Context(t, snowtest.CChainID),
		cchaintest.ChainConfig(),
		NewPending(),
		newBackend(newState(t)),
		maxSize,
		nil,
	)
	require.ErrorIs(t, err, errNilMinPrice)
}
