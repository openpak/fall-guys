package main

// Gateway request handlers, one per request type. A request with no handler gets an empty reply
// of its type and an "!! unhandled" log line.

import (
	"context"
	"errors"
	"math"
	"time"

	"openpak/fall-guys/internal/store"
)

const (
	gw     = "Catapult.Services.Gateway.Protocol.Client."
	player = "FallGuys.Player.Protocol.Client."
)

func gatewayHandlers() map[string]handler {
	return map[string]handler{
		targetingProtocol + "ResolveTargetedItemsCommand":                 storeTargets,
		gw + "AuthenticationRequest":                                      authenticate,
		player + "Profile.GetProfileQuery":                                getProfile,
		player + "Settings.GetAllSettingsQuery":                           getSettings,
		player + "Settings.ConfigureSettingsCommand":                      configureSettings,
		player + "Wallet.GetWalletQuery":                                  getWallet,
		player + "Cosmetics.GetCosmeticsCollectionQuery":                  collection,
		player + "Cosmetics.GetLoadoutQuery":                              loadout,
		player + "Cosmetics.ConfigureLoadoutCommand":                      configureLoadout,
		storeProtocol + "Commands.Retrieve.GetStoreQuery":                 getStore,
		storeProtocol + "Commands.Purchase.PurchaseBundleCommand":         purchaseBundle,
		storeProtocol + "Commands.Purchase.PurchaseSymphonyBundleCommand": purchaseSymphony,
		storeProtocol + "Commands.Retrieve.GetAllSymphonyStoresQuery":     getSymphonyStores,
		gwMM + "Fn.GetPlayerMatchmakingTokenQuery":                        getMatchmakingToken,
		gwMM + "CreateGameEntryTokenCommand":                              createGameEntryToken,
		"FallGuys.Match.Protocol.Client.MatchStatus.GetMatchStatusQuery":  getMatchStatus,
	}
}

func authenticate(g *gwSession, body map[string]any) (map[string]any, error) {
	tok, _ := body["Token"].(string)
	account, ok := g.s.checkSession(tok)
	if !ok {
		return nil, errors.New("session token not valid")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.account != "" && g.account != account {
		return nil, errors.New("account cannot change on an open connection")
	}
	g.account = account
	return map[string]any{"UserId": account}, nil
}

func (g *gwSession) acct() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.account
}

func getProfile(g *gwSession, _ map[string]any) (map[string]any, error) {
	a := g.acct()
	name := "OpenPak " + a[:4]
	return map[string]any{
		"Id": a, "PlayerName": name, "Tags": []any{},
		"InternalAccountName": map[string]any{"PlayerName": name},
		"ExternalAccountName": name, "IsBanned": false,
	}, nil
}

// settings are per account and live in Postgres (fg_settings); with no database they are refused,
// never kept in memory.
func (g *gwSession) settingsDB() (*store.DB, error) {
	if g.s.baas != nil {
		g.s.baas.mu.Lock()
		db := g.s.baas.db
		g.s.baas.mu.Unlock()
		if db != nil {
			return db, nil
		}
	}
	return nil, errors.New("settings store unavailable")
}

func getSettings(g *gwSession, _ map[string]any) (map[string]any, error) {
	db, err := g.settingsDB()
	if err != nil {
		return nil, err
	}
	v, err := db.Settings(context.Background(), g.acct())
	if err != nil {
		return nil, err
	}
	return map[string]any{"Values": v}, nil
}

func configureSettings(g *gwSession, body map[string]any) (map[string]any, error) {
	db, err := g.settingsDB()
	if err != nil {
		return nil, err
	}
	in, _ := body["Values"].(map[string]any)
	v, err := db.MergeSettings(context.Background(), g.acct(), in)
	if err != nil {
		return nil, err
	}
	return map[string]any{"Values": v}, nil
}

// The native WalletDto stores Kudos in a signed 32-bit field. Requests never
// select an account or initiate a purchase. Leave premium currencies alone.
func getWallet(g *gwSession, _ map[string]any) (map[string]any, error) {
	var kudos int64
	if account := g.acct(); account != "" && g.s.baas != nil && g.s.wallet.Key != "" && g.s.wallet.URL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if sub := g.s.baas.baas(ctx, account); sub != "" {
			snap, err := g.s.wallet.InventoryFor(ctx, sub, "")
			if err == nil && snap.Account != "" && snap.Balance > 0 {
				kudos = min(snap.Balance, int64(math.MaxInt32))
			}
		}
	}
	return map[string]any{"Kudos": kudos, "Crowns": int64(0), "CrownShards": int64(0),
		"GemsPurchased": int64(0), "GemsGranted": int64(0), "CurrencyAmounts": map[string]any{}}, nil
}
