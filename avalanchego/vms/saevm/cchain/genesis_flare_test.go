// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cchain

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/upgrade"
	"github.com/ava-labs/avalanchego/vms/saevm/cchain/cparams"

	avalanchegenesis "github.com/ava-labs/avalanchego/genesis"
	corethparams "github.com/ava-labs/avalanchego/graft/coreth/params"
	ethparams "github.com/ava-labs/libevm/params"
)

// TestFlareForkBlocks pins the Berlin (AP2) and London (AP3) activation
// heights that [parseGenesis] derives for the Flare and Songbird networks.
// Songbird and Coston activated AP3 mid-chain; the heights used to come from
// coreth's SetEthUpgrades (deleted with the pre-SAE VM) and MUST match the
// chain config the pre-Helicon node stored, or the SAE VM refuses to start on
// an existing database.
func TestFlareForkBlocks(t *testing.T) {
	tests := []struct {
		name        string
		upgrades    upgrade.Config
		genesis     string
		wantChainID int64
		wantBerlin  int64
		wantLondon  int64
	}{
		{
			name:        "flare",
			upgrades:    upgrade.Flare,
			genesis:     avalanchegenesis.FlareConfig.CChainGenesis,
			wantChainID: 14,
		},
		{
			name:        "songbird",
			upgrades:    upgrade.Songbird,
			genesis:     avalanchegenesis.SongbirdConfig.CChainGenesis,
			wantChainID: 19,
			wantLondon:  12_349_716,
		},
		{
			name:        "costwo",
			upgrades:    upgrade.Costwo,
			genesis:     avalanchegenesis.CostwoConfig.CChainGenesis,
			wantChainID: 114,
		},
		{
			name:        "coston",
			upgrades:    upgrade.Coston,
			genesis:     avalanchegenesis.CostonConfig.CChainGenesis,
			wantChainID: 16,
			wantLondon:  55_188,
		},
		{
			name:        "localflare",
			upgrades:    upgrade.LocalFlare,
			genesis:     avalanchegenesis.LocalFlareConfig.CChainGenesis,
			wantChainID: 162,
		},
		{
			name:        "local",
			upgrades:    upgrade.Local,
			genesis:     avalanchegenesis.LocalConfig.CChainGenesis,
			wantChainID: 4294967295,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require := require.New(t)
			g, err := parseGenesis(&snow.Context{NetworkUpgrades: test.upgrades}, []byte(test.genesis))
			require.NoError(err)
			require.Equal(big.NewInt(test.wantChainID), g.Config.ChainID)
			require.Equal(big.NewInt(test.wantBerlin), g.Config.BerlinBlock, "BerlinBlock")
			require.Equal(big.NewInt(test.wantLondon), g.Config.LondonBlock, "LondonBlock")
		})
	}
}

// storedUpgradeSchedule returns the upgrade schedule the pre-Helicon coreth VM
// stored in the chain database for u. It deliberately spells out coreth's
// deleted extras.GetNetworkUpgrades instead of calling [cparams.FromUpgrades],
// which it cross-checks: every fork is the Unix time of its activation, and
// the Songbird transition is only present when the network schedules it.
func storedUpgradeSchedule(u upgrade.Config) cparams.ChainConfig {
	unix := func(t time.Time) *uint64 {
		return new(uint64(t.Unix()))
	}
	var songbirdTransition *uint64
	if !u.SongbirdTransitionTime.IsZero() {
		songbirdTransition = unix(u.SongbirdTransitionTime)
	}
	return cparams.ChainConfig{
		ApricotPhase1Timestamp:      unix(u.ApricotPhase1Time),
		ApricotPhase2Timestamp:      unix(u.ApricotPhase2Time),
		ApricotPhase3Timestamp:      unix(u.ApricotPhase3Time),
		ApricotPhase4Timestamp:      unix(u.ApricotPhase4Time),
		ApricotPhase5Timestamp:      unix(u.ApricotPhase5Time),
		SongbirdTransitionTimestamp: songbirdTransition,
		ApricotPhasePre6Timestamp:   unix(u.ApricotPhasePre6Time),
		ApricotPhase6Timestamp:      unix(u.ApricotPhase6Time),
		ApricotPhasePost6Timestamp:  unix(u.ApricotPhasePost6Time),
		BanffTimestamp:              unix(u.BanffTime),
		CortinaTimestamp:            unix(u.CortinaTime),
		DurangoTimestamp:            unix(u.DurangoTime),
		EtnaTimestamp:               unix(u.EtnaTime),
		FortunaTimestamp:            unix(u.FortunaTime),
		GraniteTimestamp:            unix(u.GraniteTime),
		HeliconTimestamp:            unix(u.HeliconTime),
		IglooTimestamp:              unix(u.IglooTime),
	}
}

// TestFlareNetworkUpgradesMatchStoredConfig checks, for every Flare and
// Songbird network, that the upgrade schedule [parseGenesis] derives is
// exactly the one the pre-Helicon coreth VM stored in the chain database
// ([storedUpgradeSchedule]) and that the stored config, read back from its
// JSON encoding as on a node restart, accepts it. The SAE VM runs
// CheckCompatible against the stored config on every start
// ([genesis.verifyAndWriteBlock]), so a fork the SAE schedule lacks refuses to
// start the VM. The Songbird transition — an optional fork that only Songbird,
// Coston and Local carry — was missing until 2026-11-11, when Coston failed
// its Helicon transition with "incompatible chain config: mismatching
// SongbirdTransition fork block timestamp in database".
func TestFlareNetworkUpgradesMatchStoredConfig(t *testing.T) {
	tests := []struct {
		name               string
		upgrades           upgrade.Config
		genesis            string
		songbirdTransition bool
	}{
		{name: "flare", upgrades: upgrade.Flare, genesis: avalanchegenesis.FlareConfig.CChainGenesis},
		{name: "songbird", upgrades: upgrade.Songbird, genesis: avalanchegenesis.SongbirdConfig.CChainGenesis, songbirdTransition: true},
		{name: "costwo", upgrades: upgrade.Costwo, genesis: avalanchegenesis.CostwoConfig.CChainGenesis},
		{name: "coston", upgrades: upgrade.Coston, genesis: avalanchegenesis.CostonConfig.CChainGenesis, songbirdTransition: true},
		{name: "localflare", upgrades: upgrade.LocalFlare, genesis: avalanchegenesis.LocalFlareConfig.CChainGenesis},
		{name: "local", upgrades: upgrade.Local, genesis: avalanchegenesis.LocalConfig.CChainGenesis, songbirdTransition: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require := require.New(t)
			ctx := &snow.Context{NetworkUpgrades: test.upgrades}
			g, err := parseGenesis(ctx, []byte(test.genesis))
			require.NoError(err)

			want := storedUpgradeSchedule(test.upgrades)
			require.Equal(test.songbirdTransition, want.SongbirdTransitionTimestamp != nil)
			got := *corethparams.GetExtra(g.Config)
			got.SnowCtx = nil // not part of the schedule
			require.Equal(want, got)

			// The config the pre-Helicon node stored: the same genesis
			// carrying coreth's schedule, as read back from the database.
			storedGenesis, err := parseGenesis(ctx, []byte(test.genesis))
			require.NoError(err)
			*corethparams.GetExtra(storedGenesis.Config) = want
			storedJSON, err := json.Marshal(storedGenesis.Config)
			require.NoError(err)
			require.Equal(test.songbirdTransition, strings.Contains(string(storedJSON), `"songbirdTransitionTimestamp"`))
			stored := new(ethparams.ChainConfig)
			require.NoError(json.Unmarshal(storedJSON, stored))
			require.Equal(want, *corethparams.GetExtra(stored))

			// The SAE VM is initialised against the Helicon transition block
			// (v1.15.1) or any earlier pre-Helicon head (v1.15.2+, SAE-only);
			// the transition block is the strictest head.
			head := upgrade.UnixTimestamp(test.upgrades.HeliconTime)
			compatErr := stored.CheckCompatible(g.Config, 1, head)
			require.Nil(compatErr, "stored chain config rejects the SAE one: %v", compatErr)

			// Negative control on the networks that carry the transition: the
			// upstream schedule has no Songbird transition and the stored
			// config must reject it — that is what v1.15.0/v1.15.1 shipped.
			if !test.songbirdTransition {
				return
			}
			upstream, err := parseGenesis(ctx, []byte(test.genesis))
			require.NoError(err)
			corethparams.GetExtra(upstream.Config).SongbirdTransitionTimestamp = nil
			compatErr = stored.CheckCompatible(upstream.Config, 1, head)
			require.NotNil(compatErr)
			require.ErrorContains(compatErr, "Songbird Transition fork block timestamp")
		})
	}
}
