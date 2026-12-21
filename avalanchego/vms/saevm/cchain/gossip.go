// Copyright (C) 2019, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package cchain

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/avalanchego/network/p2p/gossip"
	"github.com/ava-labs/avalanchego/utils/hashing"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/tx"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/txpool"
)

var _ gossip.Gossipable = (*gossipTx)(nil)

type gossipTx struct {
	tx  *tx.Tx
	id  ids.ID
	raw []byte
}

func toGossipTx(t *tx.Tx) *gossipTx {
	if t == nil {
		return nil
	}
	raw, err := t.Bytes()
	if err != nil {
		return &gossipTx{tx: t}
	}
	return &gossipTx{
		tx:  t,
		id:  hashing.ComputeHash256Array(raw),
		raw: raw,
	}
}

func (t *gossipTx) GossipID() ids.ID {
	if len(t.raw) > 0 {
		return t.id
	}
	return t.tx.ID()
}

func (t *gossipTx) toTx() *tx.Tx { return t.tx }

var _ gossip.Marshaller[*gossipTx] = gossipMarshaller{}

type gossipMarshaller struct{}

func (gossipMarshaller) MarshalGossip(t *gossipTx) ([]byte, error) {
	if len(t.raw) > 0 {
		return t.raw, nil
	}
	return t.tx.Bytes()
}

const maxGossipTxBytes = 64 * 1024 // 64 KiB; normal P<->C atomic txs are < 4 KiB

var errGossipTxTooLarge = errors.New("atomic tx exceeds max gossip size")

func (gossipMarshaller) UnmarshalGossip(b []byte) (*gossipTx, error) {
	if len(b) > maxGossipTxBytes {
		return nil, fmt.Errorf("%w: %d > %d", errGossipTxTooLarge, len(b), maxGossipTxBytes)
	}
	t, err := tx.Parse(b)
	if err != nil {
		return nil, err
	}
	raw := bytes.Clone(b)
	return &gossipTx{
		tx:  t,
		id:  hashing.ComputeHash256Array(raw),
		raw: raw,
	}, nil
}

var _ gossip.Set[*gossipTx] = (*gossipTxPool)(nil)

type gossipTxPool struct {
	*txpool.Txpool
}

func newGossipTxPool(pool *txpool.Txpool) *gossipTxPool {
	return &gossipTxPool{Txpool: pool}
}

func (p *gossipTxPool) Add(t *gossipTx) error {
	return p.Txpool.Add(t.toTx())
}

func (p *gossipTxPool) Iterate(yield func(*gossipTx) bool) {
	for e := range p.Txpool.IterEntries() {
		if !yield(&gossipTx{
			tx:  e.Tx,
			id:  e.ID,
			raw: e.Bytes,
		}) {
			return
		}
	}
}
