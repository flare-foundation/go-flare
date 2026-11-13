// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package pchaingateway

// Exported for the external pchaingateway_test package. The tests cannot live
// in this package: precompiletest reaches graft/coreth/params (through the
// C-Chain's extstate), and params dispatches calls to this package.
const (
	ReasonHeightNotCommitted    = reasonHeightNotCommitted
	ReasonHeightAboveBound      = reasonHeightAboveBound
	ReasonInvalidInput          = reasonInvalidInput
	ReasonPageSizeExceedsCap    = reasonPageSizeExceedsCap
	ReasonTxIndexOutOfRange     = reasonTxIndexOutOfRange
	ReasonUnsupportedTx         = reasonUnsupportedTx
	ReasonInputIndexOutOfRange  = reasonInputIndexOutOfRange
	ReasonOutputIndexOutOfRange = reasonOutputIndexOutOfRange
)

var (
	ErrPChainReaderUnavailable = errPChainReaderUnavailable
	ErrChainContextUnavailable = errChainContextUnavailable

	RevertReason         = revertReason
	ToTx                 = toTx
	ToInput              = toInput
	ToOutput             = toOutput
	StakeOwnerCandidates = stakeOwnerCandidates
	SignatureOf          = signatureOf
	CChainOwner          = cChainOwner
	SmallestBech32       = smallestBech32
)
