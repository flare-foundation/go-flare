// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package params

import "math/big"

// Flare Chain IDs.
var (
	FlareChainID      = big.NewInt(14)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-14.json
	CostonChainID     = big.NewInt(16)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-16.json
	SongbirdChainID   = big.NewInt(19)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-19.json
	CostwoChainID     = big.NewInt(114) // TO-DO: Register with https://github.com/ethereum-lists
	LocalFlareChainID = big.NewInt(162)
	LocalChainID      = big.NewInt(4294967295)
)
