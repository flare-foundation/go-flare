// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cparams_test

import (
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/upgrade"
	"github.com/ava-labs/avalanchego/utils/constants"

	corethparams "github.com/ava-labs/avalanchego/graft/coreth/params"
	ethparams "github.com/ava-labs/libevm/params"

	. "github.com/ava-labs/avalanchego/vms/saevm/cchain/cparams"
)

// The Songbird transition is an optional fork: it may stay unscheduled while
// later forks are scheduled, but once scheduled it must be ordered.
func TestCheckConfigForkOrderSongbirdTransition(t *testing.T) {
	tests := map[string]struct {
		songbirdTransitionTimestamp *uint64
		apricotPhasePre6Timestamp   *uint64
		wantErr                     string
	}{
		"omitted songbird transition is allowed before pre6": {
			apricotPhasePre6Timestamp: new(uint64(10)),
		},
		"songbird transition before pre6 is allowed": {
			songbirdTransitionTimestamp: new(uint64(5)),
			apricotPhasePre6Timestamp:   new(uint64(10)),
		},
		"songbird transition without later forks is allowed": {
			songbirdTransitionTimestamp: new(uint64(5)),
		},
		"songbird transition after pre6 is rejected": {
			songbirdTransitionTimestamp: new(uint64(15)),
			apricotPhasePre6Timestamp:   new(uint64(10)),
			wantErr:                     "Songbird Transition enabled at timestamp 15, but Apricot Phase Pre 6 enabled at timestamp 10",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := corethparams.WithExtra(&ethparams.ChainConfig{}, &ChainConfig{
				ApricotPhase1Timestamp:      new(uint64),
				ApricotPhase2Timestamp:      new(uint64),
				ApricotPhase3Timestamp:      new(uint64),
				ApricotPhase4Timestamp:      new(uint64),
				ApricotPhase5Timestamp:      new(uint64),
				SongbirdTransitionTimestamp: test.songbirdTransitionTimestamp,
				ApricotPhasePre6Timestamp:   test.apricotPhasePre6Timestamp,
			})

			err := c.CheckConfigForkOrder()
			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}

	// A fork before the unscheduled optional one is still required.
	t.Run("gap before omitted songbird transition is rejected", func(t *testing.T) {
		c := corethparams.WithExtra(&ethparams.ChainConfig{}, &ChainConfig{
			ApricotPhase1Timestamp:    new(uint64),
			ApricotPhase2Timestamp:    new(uint64),
			ApricotPhase3Timestamp:    new(uint64),
			ApricotPhase4Timestamp:    new(uint64),
			ApricotPhasePre6Timestamp: new(uint64(10)),
		})
		require.ErrorContains(t, c.CheckConfigForkOrder(), "Apricot Phase 5 not enabled, but Apricot Phase Pre 6 enabled")
	})
}

// A stored Songbird/Coston chain config carries the transition; a new config
// that reschedules or drops it after activation must be refused.
func TestCheckCompatibleSongbirdTransition(t *testing.T) {
	newEthConfig := func(ts *uint64) *ethparams.ChainConfig {
		return corethparams.WithExtra(&ethparams.ChainConfig{}, &ChainConfig{SongbirdTransitionTimestamp: ts})
	}
	const headTime = 30

	tests := map[string]struct {
		stored, new *uint64
		want        *ethparams.ConfigCompatError
	}{
		"identical": {
			stored: new(uint64(10)),
			new:    new(uint64(10)),
		},
		"rescheduled after activation": {
			stored: new(uint64(10)),
			new:    new(uint64(20)),
			want: &ethparams.ConfigCompatError{
				What:         "Songbird Transition fork block timestamp",
				StoredTime:   new(uint64(10)),
				NewTime:      new(uint64(20)),
				RewindToTime: 9,
			},
		},
		"dropped after activation": {
			stored: new(uint64(10)),
			want: &ethparams.ConfigCompatError{
				What:         "Songbird Transition fork block timestamp",
				StoredTime:   new(uint64(10)),
				RewindToTime: 9,
			},
		},
		"rescheduled before activation": {
			stored: new(uint64(40)),
			new:    new(uint64(50)),
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := newEthConfig(test.stored).CheckCompatible(newEthConfig(test.new), 0, headTime)
			require.Equal(t, test.want, got)
		})
	}
}

func TestFromUpgradesSongbirdTransition(t *testing.T) {
	t.Run("omitted transition remains nil", func(t *testing.T) {
		require.Nil(t, FromUpgrades(upgrade.Config{}).SongbirdTransitionTimestamp)
	})

	t.Run("zero transition is initially active", func(t *testing.T) {
		c := FromUpgrades(upgrade.Config{SongbirdTransitionTime: upgrade.ZeroTime})
		require.Equal(t, new(uint64), c.SongbirdTransitionTimestamp)
		require.True(t, c.IsSongbirdTransition(0))
	})

	t.Run("configured transition is preserved", func(t *testing.T) {
		transitionTime := time.Unix(100, 0)
		c := FromUpgrades(upgrade.Config{SongbirdTransitionTime: transitionTime})
		require.Equal(t, new(uint64(100)), c.SongbirdTransitionTimestamp)
		require.False(t, c.IsSongbirdTransition(99))
		require.True(t, c.IsSongbirdTransition(100))
	})

	// Only the Songbird-family networks schedule the transition.
	for name, test := range map[string]struct {
		upgrades  upgrade.Config
		scheduled bool
	}{
		"flare":      {upgrade.GetConfig(constants.FlareID), false},
		"costwo":     {upgrade.GetConfig(constants.CostwoID), false},
		"localflare": {upgrade.GetConfig(constants.LocalFlareID), false},
		"songbird":   {upgrade.GetConfig(constants.SongbirdID), true},
		"coston":     {upgrade.GetConfig(constants.CostonID), true},
		"local":      {upgrade.GetConfig(constants.LocalID), true},
	} {
		t.Run(name, func(t *testing.T) {
			got := FromUpgrades(test.upgrades).SongbirdTransitionTimestamp
			require.Equal(t, test.scheduled, got != nil)
		})
	}
}

// The transition is part of the stored chain config JSON under the key the
// pre-Helicon coreth VM wrote.
func TestSongbirdTransitionJSON(t *testing.T) {
	const want = `{"chainId": 19, "apricotPhase5BlockTimestamp": 1, "songbirdTransitionTimestamp": 2, "apricotPhasePre6BlockTimestamp": 3}`
	config := ChainConfig{
		ApricotPhase5Timestamp:      new(uint64(1)),
		SongbirdTransitionTimestamp: new(uint64(2)),
		ApricotPhasePre6Timestamp:   new(uint64(3)),
	}

	got, err := json.Marshal(corethparams.WithExtra(&ethparams.ChainConfig{ChainID: big.NewInt(19)}, &config))
	require.NoError(t, err)
	require.JSONEq(t, want, string(got))

	var parsed ethparams.ChainConfig
	require.NoError(t, json.Unmarshal([]byte(want), &parsed))
	require.Equal(t, &config, corethparams.GetExtra(&parsed))
}

func TestNetworkClassification(t *testing.T) {
	tests := map[uint32]struct {
		songbird, flareFamily bool
	}{
		constants.FlareID:      {false, true},
		constants.CostwoID:     {false, true},
		constants.LocalFlareID: {false, true},
		constants.SongbirdID:   {true, true},
		constants.CostonID:     {true, true},
		constants.LocalID:      {true, true},
		constants.MainnetID:    {false, false},
	}
	for networkID, want := range tests {
		t.Run(constants.NetworkName(networkID), func(t *testing.T) {
			c := &ChainConfig{SnowCtx: &snow.Context{NetworkID: networkID}}
			require.Equal(t, want.songbird, c.IsSongbirdCode(), "IsSongbirdCode")
			require.Equal(t, want.flareFamily, c.IsFlareFamilyCode(), "IsFlareFamilyCode")
		})
	}

	t.Run("nil config", func(t *testing.T) {
		var c *ChainConfig
		require.False(t, c.IsSongbirdCode())
		require.False(t, c.IsFlareFamilyCode())
	})

	// A config that lost its context must fail loud instead of silently
	// selecting Avalanche semantics on a Flare network.
	t.Run("missing SnowCtx panics", func(t *testing.T) {
		c := &ChainConfig{}
		require.Panics(t, func() { c.IsSongbirdCode() })
		require.Panics(t, func() { c.IsFlareFamilyCode() })
	})
}
