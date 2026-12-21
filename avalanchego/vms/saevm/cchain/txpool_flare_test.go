// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cchain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ava-labs/avalanchego/snow/snowtest"
	"github.com/ava-labs/avalanchego/upgrade"
	"github.com/ava-labs/avalanchego/upgrade/upgradetest"
	"github.com/ava-labs/avalanchego/utils/constants"
	"github.com/ava-labs/avalanchego/vms/components/gas"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/dynamic"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/tx/txtest"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/txpool"
)

// TestIssueTxBelowMinPrice asserts that the cross-chain pool of a running VM
// refuses transactions that pay less than the ACP-283 minimum gas price
// (FV-0013). It fails if [VM.Initialize] builds the pool with upstream's
// [txpool.New] instead of [txpool.NewWithMinPrice].
func TestIssueTxBelowMinPrice(t *testing.T) {
	// An export whose outputs equal its inputs burns nothing, so its fee cap
	// is 0. That is below every minimum price, including upstream's 1 wei.
	t.Run("burns_nothing", func(t *testing.T) {
		key := txtest.NewKey(t)
		ctx, sut := newSUT(t, withMaxAllocFor(key.EthAddress()))
		require.Equalf(t, gas.Price(1), sut.crossChainMinPrice(), "%T.crossChainMinPrice()", sut.VM)

		const fee = 0
		w := newWallet(key, sut.ctx, sut.Client)
		stx, _ := w.newExportTx(t, snowtest.XChainID, fee, txtest.NewTransferOutput(1, key.Address()))

		err := sut.IssueTx(ctx, stx)
		require.ErrorContainsf(t, err, txpool.ErrFeeCapBelowMinPrice.Error(), "%T.IssueTx()", sut.Client)
		require.Zerof(t, sut.pending.Len(), "%T.Len()", sut.pending)
	})

	// On a Flare-family network the minimum price is the 500 GWei floor, both
	// across the Helicon transition (the parent header carries no exponent)
	// and after it (the header does).
	t.Run("flare_family_floor", func(t *testing.T) {
		key := txtest.NewKey(t)
		// Schedule Helicon after the other upgrades so the genesis block
		// predates it and carries no MinPriceExponent, mirroring the last
		// coreth block on a live network.
		heliconTime := upgrade.InitiallyActiveTime.Add(5 * time.Second)
		timeOpt, _ := withVMTime(heliconTime)
		ctx, sut := newSUT(t,
			withNetworkID(constants.FlareID),
			withMaxAllocFor(key.EthAddress()),
			withUpgradeTime(upgradetest.Helicon, heliconTime),
			timeOpt,
		)
		w := newWallet(key, sut.ctx, sut.Client)
		floor := dynamic.FlareInitialPriceExponent.Price()

		const (
			// Fee caps are burned nAVAX * 1e9 / gas, with gas ~ 11,000.
			cheapFee  = 1             // ~ 0.00009 GWei; clears upstream's 1 wei
			payingFee = 1_000_000_000 // ~ 88,000 GWei
		)
		issueCheap := func(when string) {
			t.Helper()

			nonce := w.nonce
			stx, _ := w.newExportTx(t, snowtest.XChainID, cheapFee, txtest.NewTransferOutput(1, key.Address()))
			w.nonce = nonce // the tx is refused, so its nonce stays free

			require.Equalf(t, floor, sut.crossChainMinPrice(), "%T.crossChainMinPrice() %s", sut.VM, when)
			err := sut.IssueTx(ctx, stx)
			require.ErrorContainsf(t, err, txpool.ErrFeeCapBelowMinPrice.Error(), "%T.IssueTx() %s", sut.Client, when)
			require.Zerof(t, sut.pending.Len(), "%T.Len() %s", sut.pending, when)
		}

		issueCheap("before the first SAE block")

		// A paying export is admitted and included, so the floor does not
		// stand in the way of honest transactions.
		stx, _ := w.newExportTx(t, snowtest.XChainID, payingFee, txtest.NewTransferOutput(1, key.Address()))
		blk := sut.issueAndExecute(ctx, t, stx)
		sut.assertTxAccepted(ctx, t, stx, blk.NumberU64())

		issueCheap("after the first SAE block")
	})
}
