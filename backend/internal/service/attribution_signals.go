package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/reqctx"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
)

// attributionNetworkWindow is how far back a partner's device counts as "the
// same network" as a new sign-up.
const attributionNetworkWindow = 30 * 24 * time.Hour

// AttributionSignals asks the self-referral questions of a new sign-up; the
// referral loop and the creator program share it so they cannot drift.
type AttributionSignals struct {
	repo   repository.AttributionSignalRepository
	secret string
}

// NewAttributionSignals returns the shared checker; secret keys the IP hash.
func NewAttributionSignals(repo repository.AttributionSignalRepository, ipHashSecret string) AttributionSignals {
	return AttributionSignals{repo: repo, secret: ipHashSecret}
}

// SignalResult is what the checks found.
type SignalResult struct {
	// IPHash is the keyed hash of the request's address ("" when unknown).
	IPHash string
	// Self: the sign-up's browser was first linked to the partner's account.
	Self bool
	// SharedBrowser: the browser belongs to another account than the new one.
	SharedBrowser bool
	// SameNetwork: the partner has an active device on the sign-up's network.
	SameNetwork bool
}

// IPHash hashes the request's address the way every attribution does.
func (a AttributionSignals) IPHash(ctx context.Context) string {
	return security.Keyed(a.secret, reqctx.MetaFrom(ctx).IP, 32)
}

// Check examines a sign-up of newUser for the partner account partner (uuid.Nil
// when the partner has no account yet: only the hash is returned). The network
// query is skipped when the browser already proves a self-referral.
func (a AttributionSignals) Check(ctx context.Context, newUser, partner uuid.UUID, anonymousID string, now time.Time) SignalResult {
	res := SignalResult{IPHash: a.IPHash(ctx)}
	if partner == uuid.Nil {
		return res
	}
	owner := uuid.Nil
	if ValidAnonymousID(anonymousID) {
		var err error
		owner, err = a.repo.VisitorOwner(ctx, anonymousID)
		warnErr(ctx, "attribution: check the browser link", err)
	}
	if owner == partner {
		res.Self = true
		return res
	}
	res.SharedBrowser = owner != uuid.Nil && owner != newUser
	shared, err := a.repo.SharesSessionNetwork(ctx, partner, res.IPHash, now.Add(-attributionNetworkWindow))
	warnErr(ctx, "attribution: check the network", err)
	res.SameNetwork = shared
	return res
}
