// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package txpool

import (
	"errors"
	"fmt"

	"github.com/ava-labs/libevm/params"

	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/vms/components/gas"
	"github.com/ava-labs/avalanchego/vms/saevm/hook"
)

// MinPrice returns the lowest gas price, in wei, that the next block can
// charge: the floor of its base fee. It is called on every [Txpool.Add] and
// MUST be safe for concurrent use.
type MinPrice func() gas.Price

var (
	// ErrFeeCapBelowMinPrice is returned by [Txpool.Add] when the transaction
	// pays less per unit of gas than the minimum gas price.
	ErrFeeCapBelowMinPrice = errors.New("fee cap below minimum gas price")

	errNilMinPrice = errors.New("nil minimum gas price")
)

// NewWithMinPrice is [New] for a pool that also refuses transactions whose fee
// cap is below minPrice.
//
// The block builder drops such a transaction every time it is offered, because
// the base fee is never below the minimum price. Nothing else removes it from
// the pool: a transaction only leaves when an executed block consumes one of
// its inputs, or when a higher-paying transaction displaces it. A transaction
// that burns nothing therefore costs its sender nothing, stays for as long as
// its inputs are left unspent, keeps the node asking to build a block, and has
// its signatures verified again on every attempt.
func NewWithMinPrice(
	snowCtx *snow.Context,
	chainConfig *params.ChainConfig,
	pending *Pending,
	chain Backend,
	maxSize int,
	minPrice MinPrice,
) (*Txpool, error) {
	if minPrice == nil {
		return nil, errNilMinPrice
	}
	p, err := New(snowCtx, chainConfig, pending, chain, maxSize)
	if err != nil {
		return nil, err
	}
	p.minPrice = minPrice
	return p, nil
}

// verifyFeeCap returns [ErrFeeCapBelowMinPrice] if op pays less per unit of gas
// than the minimum gas price. A pool constructed with [New] has no minimum.
//
// The minimum price is a lower bound of the base fee, not the base fee itself:
// a transaction that clears it may still have to wait for the base fee to come
// down, as in the EVM transaction pool, but a transaction that a block could
// include is never refused.
func (p *Txpool) verifyFeeCap(op hook.Op) error {
	if p.minPrice == nil {
		return nil
	}
	if minPrice := p.minPrice(); op.GasFeeCap.LtUint64(uint64(minPrice)) {
		return fmt.Errorf("%w: %s < %d", ErrFeeCapBelowMinPrice, op.GasFeeCap.Dec(), minPrice)
	}
	return nil
}
