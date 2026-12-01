// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package core

import (
	"math/big"
	"os"
	"testing"

	"github.com/ava-labs/avalanchego/graft/coreth/params"
	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/utils/constants"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/cparams"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/libevm"

	ethparams "github.com/ava-labs/libevm/params"
)

// TestMain registers the C-Chain's libevm hooks and payloads, as the node's
// main package does, so that the legacy StateTransition under test resolves
// the coreth rules extras.
func TestMain(m *testing.M) {
	libevm.RegisterExtras()
	os.Exit(m.Run())
}

// testFlareChainConfig returns a chain config with the Flare chain ID and every
// upgrade up to Granite active from genesis (the former
// params.TestFlareChainConfig; upstream removed the Test*ChainConfig ladder in
// v1.15.3). It MUST be called after [TestMain] registered the extras.
//
// The SnowCtx carries a non-Flare network ID on purpose, as the config it
// replaces did: the legacy transaction code under test keys on the chain ID.
func testFlareChainConfig() *ethparams.ChainConfig {
	return params.WithExtra(
		&ethparams.ChainConfig{
			ChainID:             params.FlareChainID,
			HomesteadBlock:      big.NewInt(0),
			DAOForkBlock:        big.NewInt(0),
			DAOForkSupport:      true,
			EIP150Block:         big.NewInt(0),
			EIP155Block:         big.NewInt(0),
			EIP158Block:         big.NewInt(0),
			ByzantiumBlock:      big.NewInt(0),
			ConstantinopleBlock: big.NewInt(0),
			PetersburgBlock:     big.NewInt(0),
			IstanbulBlock:       big.NewInt(0),
			MuirGlacierBlock:    big.NewInt(0),
			BerlinBlock:         big.NewInt(0),
			LondonBlock:         big.NewInt(0),
			ShanghaiTime:        new(uint64),
			CancunTime:          new(uint64),
		},
		&cparams.ChainConfig{
			ApricotPhase1Timestamp:     new(uint64),
			ApricotPhase2Timestamp:     new(uint64),
			ApricotPhase3Timestamp:     new(uint64),
			ApricotPhase4Timestamp:     new(uint64),
			ApricotPhase5Timestamp:     new(uint64),
			ApricotPhasePre6Timestamp:  new(uint64),
			ApricotPhase6Timestamp:     new(uint64),
			ApricotPhasePost6Timestamp: new(uint64),
			BanffTimestamp:             new(uint64),
			CortinaTimestamp:           new(uint64),
			DurangoTimestamp:           new(uint64),
			EtnaTimestamp:              new(uint64),
			FortunaTimestamp:           new(uint64),
			GraniteTimestamp:           new(uint64),
			SnowCtx:                    &snow.Context{NetworkID: constants.MainnetID},
		},
	)
}
