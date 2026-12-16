package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"time"

	emit "github.com/openpak/rewards-emit"
)

const storeProtocol = "FallGuys.Store.Protocol.Client."
const rewardsSection = "openpak_rewards"

type dto = map[string]any

// The adapter only accepts permanent cosmetic content references. Each
// game_ref must be a real row in the corresponding title content table.
type cosmeticSlot struct{ table, collection, field, command string }

var slots = map[string]cosmeticSlot{
	"upper":     {"costumes_upper", "UpperCostumePieces", "Upper", "UpperPieceId"},
	"lower":     {"costumes_lower", "LowerCostumePieces", "Lower", "LowerPieceId"},
	"faceplate": {"costumes_faceplates", "Faceplates", "Faceplate", "FaceplateId"},
	"colour":    {"costumes_colour_schemes", "ColourSchemes", "ColourScheme", "ColourSchemeId"},
	"pattern":   {"costumes_patterns", "Patterns", "Pattern", "PatternId"},
}

func (g *gwSession) walletSubject(ctx context.Context) (string, error) {
	if account := g.acct(); account != "" && g.s.baas != nil {
		if sub := g.s.baas.baas(ctx, account); sub != "" {
			return sub, nil
		}
	}
	return "", errors.New("no linked wallet")
}

func cosmeticItem(ref emit.Ref) dto {
	return dto{"Id": ref.GameRef, "ContentId": ref.GameRef, "ContentType": slots[ref.Slot].table, "Quantity": int64(1)}
}

func cosmetics(snap emit.Snapshot, wearing bool) dto {
	out := dto{}
	for _, refs := range [][]emit.Ref{snap.Base, snap.Owned} {
		for _, ref := range refs {
			slot, ok := slots[ref.Slot]
			if !ok || ref.GameRef == "" {
				continue
			}
			entry := dto{"Item": cosmeticItem(ref)}
			if wearing {
				if snap.Equipped[ref.Slot] == ref.GameRef {
					out[slot.field] = entry
				}
			} else {
				list, _ := out[slot.collection].([]any)
				out[slot.collection] = append(list, entry)
			}
		}
	}
	return out
}

func collection(g *gwSession, _ dto) (dto, error) { return readCosmetics(g, false) }
func loadout(g *gwSession, _ dto) (dto, error)    { return readCosmetics(g, true) }
func readCosmetics(g *gwSession, wearing bool) (dto, error) {
	if g.s.pointsStore == "" {
		return dto{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	sub, err := g.walletSubject(ctx)
	if err != nil {
		return nil, err
	}
	inv, err := g.s.wallet.InventoryFor(ctx, sub, "")
	if err != nil {
		return nil, err
	}
	return cosmetics(inv, wearing), nil
}

func configureLoadout(g *gwSession, body dto) (dto, error) {
	if g.s.pointsStore == "" {
		return dto{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sub, err := g.walletSubject(ctx)
	if err != nil {
		return nil, err
	}
	inv, err := g.s.wallet.InventoryFor(ctx, sub, "")
	if err != nil {
		return nil, err
	}
	if inv.Account == "" || inv.Frozen {
		return nil, errors.New("inventory unavailable")
	}
	changes := map[string]string{}
	for key, slot := range slots {
		ref, _ := body[slot.command].(string)
		if ref == "" || ref == inv.Equipped[key] {
			continue
		}
		for _, list := range [][]emit.Ref{inv.Base, inv.Owned} {
			for _, it := range list {
				if it.Slot == key && it.GameRef == ref {
					changes[key] = ref
				}
			}
		}
		if changes[key] == "" {
			return nil, errors.New("cosmetic is not owned")
		}
	}
	// Validate the entire selection before writing. Rewards independently
	// checks ownership on each slot, including changes since the read.
	for key, ref := range changes {
		inv, err = g.s.wallet.SetEquipped(ctx, sub, key, ref)
		if err != nil {
			return nil, err
		}
	}
	return cosmetics(inv, true), nil
}

func bundleID(account string, it emit.Ref) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d", account, it.Slot, it.GameRef, it.Price)))
	return fmt.Sprintf("op_%x", hash[:16])
}
func (s *server) sellable(it emit.Ref) bool {
	slot, ok := slots[it.Slot]
	return ok && it.GameRef != "" && it.Price > 0 && it.Price <= math.MaxInt32 && s.hasRow != nil && s.hasRow("currencies", "kudos") && s.hasRow(slot.table, it.GameRef)
}
func bundle(owner string, it emit.Ref) dto {
	payment := dto{"$type": storeProtocol + "Dtos.ItemPaymentDto", "Items": []any{dto{"Type": "currencies", "Id": "kudos", "Quantity": int64(it.Price)}}}
	return dto{"Id": bundleID(owner, it), "CategoryName": "OpenPak Rewards", "Stock": int64(1), "PaymentOptions": []any{payment}, "Reward": dto{"Items": []any{cosmeticItem(it)}}}
}

func getStore(g *gwSession, body dto) (dto, error) {
	id := g.s.pointsStore
	if id == "" || body["StoreId"] != id {
		return dto{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	sub, err := g.walletSubject(ctx)
	if err != nil {
		return nil, err
	}
	snap, err := g.s.wallet.Offers(ctx, sub)
	if err != nil {
		return nil, err
	}
	if snap.Account == "" {
		return dto{}, nil
	}
	var offers []any
	for _, it := range snap.Items {
		if g.s.sellable(it) && !it.Owned {
			offers = append(offers, bundle(snap.Account, it))
		}
	}
	return dto{"Id": id, "Sections": []any{dto{"Id": rewardsSection, "Name": "OpenPak Rewards", "Bundles": offers}}}, nil
}

func purchaseBundle(g *gwSession, body dto) (dto, error) {
	payment, _ := body["Payment"].(dto)
	lines, _ := payment["Lines"].([]any)
	if g.s.pointsStore == "" || payment["$type"] != storeProtocol+"Commands.Purchase.ItemPaymentOption" || payment["StoreId"] != g.s.pointsStore || payment["StoreSectionId"] != rewardsSection || len(lines) != 1 {
		return nil, errors.New("unsupported payment")
	}
	line, _ := lines[0].(dto)
	if line["ItemId"] != "kudos" {
		return nil, errors.New("only Kudos are supported")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	sub, err := g.walletSubject(ctx)
	if err != nil {
		return nil, err
	}
	snap, err := g.s.wallet.Offers(ctx, sub)
	if err != nil {
		return nil, err
	}
	if snap.Account == "" {
		return nil, errors.New("unlinked wallet")
	}
	for _, it := range snap.Items {
		id := bundleID(snap.Account, it)
		if !g.s.sellable(it) || payment["StoreBundleId"] != id || line["Quantity"] != int64(it.Price) {
			continue
		}
		if !it.Owned {
			receipt, err := g.s.wallet.Buy(ctx, sub, it.GameRef, id, it.Price)
			if err != nil {
				return nil, err
			}
			if receipt.Receipt <= 0 {
				return nil, errors.New("unconfirmed purchase")
			}
		}
		change := dto{"Item": cosmeticItem(it), "DesiredQty": int64(1), "GivenQty": int64(1), "QtyAfterChange": int64(1)}
		added := dto{"ContentId": it.GameRef, "ContentType": slots[it.Slot].table, "Changes": []any{change}}
		return dto{"Items": []any{added}, "PurchasedBundles": []any{bundle(snap.Account, it)}}, nil
	}
	return nil, errors.New("offer unavailable or price changed")
}

func requiresConfirmation(name string) bool {
	switch name {
	case storeProtocol + "Commands.Purchase.PurchaseBundleCommand",
		storeProtocol + "Commands.Purchase.PurchaseSymphonyBundleCommand",
		player + "Cosmetics.ConfigureLoadoutCommand":
		return true
	}
	return false
}

func unsupportedPurchase(*gwSession, dto) (dto, error) {
	return nil, errors.New("unsupported payment")
}
