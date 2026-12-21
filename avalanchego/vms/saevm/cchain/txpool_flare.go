// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cchain

import (
	"github.com/ava-labs/avalanchego/vms/components/gas"

	corethparams "github.com/ava-labs/avalanchego/graft/coreth/params"
)

// crossChainMinPrice returns the ACP-283 minimum gas price of a block built on
// the preferred block, which is the admission floor of the cross-chain
// transaction pool (see [txpool.NewWithMinPrice]).
//
// The gas configuration of a block is the one its parent's header selects
// ([hooks.GasConfigAfter]), so this is exactly the floor of the base fee that
// the builder will next compare fee caps against. It moves by at most 0.02%
// per block ([dynamic.PriceExponent.Toward]).
func (vm *VM) crossChainMinPrice() gas.Price {
	parent := vm.VM.GetPreference().Header()
	return priceExponent(corethparams.GetExtra(vm.chainConfig), parent).Price()
}
