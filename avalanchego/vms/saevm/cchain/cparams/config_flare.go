// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cparams

import (
	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/upgrade"
	"github.com/ava-labs/avalanchego/utils/constants"
)

// songbirdTransitionTimestamp returns the Songbird transition time of u, or
// nil when u does not schedule it. The transition is an optional fork that only
// the Songbird-family networks schedule. It must keep being derived exactly as
// the pre-Helicon coreth VM did, because that is the chain config stored on
// every existing Songbird and Coston database: the compatibility check on
// startup refuses a schedule that lacks a fork the stored one has activated.
func songbirdTransitionTimestamp(u upgrade.Config) *uint64 {
	if u.SongbirdTransitionTime.IsZero() {
		return nil
	}
	return new(upgrade.UnixTimestamp(u.SongbirdTransitionTime))
}

// IsSongbirdTransition returns whether time represents a block with a
// timestamp after the Songbird transition (to the common Flare codebase) time.
func (c *ChainConfig) IsSongbirdTransition(time uint64) bool {
	return isTimestampForked(c.SongbirdTransitionTimestamp, time)
}

// requireSnowCtx returns the Avalanche context, panicking if it is nil.
//
// Network classification (Songbird / Flare-family) is consensus-relevant: it
// selects the ACP-283 minimum gas price floor and the Flare/Songbird
// transaction-application rules. SnowCtx is populated during VM initialization
// (see parseGenesis) and is intentionally not serialized (json:"-"). A nil
// value here therefore means the config never went through initialization or
// lost its context (e.g. a JSON/DB round-trip). Rather than silently falling
// back to Avalanche semantics — which would mis-activate consensus rules on a
// Flare/Songbird network — we fail loud.
func (c *ChainConfig) requireSnowCtx(caller string) *snow.Context {
	if c.SnowCtx == nil {
		panic("cparams.ChainConfig." + caller + ": SnowCtx is nil; network classification requires the SnowCtx set during VM initialization")
	}
	return c.SnowCtx
}

// IsSongbirdCode returns true if this is a Songbird-related network (Songbird,
// Coston, or Local). This is determined by the network ID from the Avalanche
// context.
func (c *ChainConfig) IsSongbirdCode() bool {
	if c == nil {
		return false
	}
	networkID := c.requireSnowCtx("IsSongbirdCode").NetworkID
	return networkID == constants.SongbirdID || networkID == constants.CostonID || networkID == constants.LocalID
}

// IsFlareFamilyCode returns true if this is any Flare- or Songbird-family
// network (Flare, Costwo, LocalFlare, Songbird, Coston, Local).
func (c *ChainConfig) IsFlareFamilyCode() bool {
	if c == nil {
		return false
	}
	id := c.requireSnowCtx("IsFlareFamilyCode").NetworkID
	return constants.IsFlareNetworkID(id) || constants.IsSgbNetworkID(id)
}
