package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	emit "github.com/openpak/rewards-emit"
	"openpak/fall-guys/internal/catapult"
	"openpak/fall-guys/internal/cms"
)

func TestStoreTargetsDisabled(t *testing.T) {
	for _, g := range []*gwSession{{s: &server{}, account: "session"}, {s: &server{pointsStore: "primary"}}} {
		out, err := gatewayHandlers()[targetingProtocol+"ResolveTargetedItemsCommand"](g, nil)
		if err != nil || len(out) != 0 {
			t.Fatal("unexpected shop targets")
		}
	}
}

func TestStarterLoadout(t *testing.T) {
	g := &gwSession{s: &server{}}
	for _, fn := range []handler{loadout, configureLoadout} {
		out, err := fn(g, nil)
		wheels, _ := out["SocialWheels"].([]any)
		if err != nil || len(wheels) != 2 || len(out) != 1 {
			t.Fatalf("invalid starter loadout %v %v", out, err)
		}
	}
}

func TestKudosShop(t *testing.T) {
	ref := emit.Ref{Slot: "colour", GameRef: "test_colour", Price: 30}
	snap := emit.Snapshot{Account: "owner", Balance: 129, Items: []emit.Ref{ref}, Equipped: map[string]string{}}
	debits := 0
	serverHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body dto
		if r.Method != "GET" {
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["subject"] != "linked" || body["game"] != "fall-guys" || body["game_ref"] != ref.GameRef {
				t.Error("wrong wallet owner or ref")
			}
		} else if r.URL.Query().Get("subject") != "linked" {
			t.Error("wrong subject")
		}
		switch r.URL.Path {
		case "/internal/v1/adapter/shop", "/internal/v1/adapter/inventory":
		case "/internal/v1/adapter/redeem":
			if body["expected_price"] != float64(30) || body["trans_id"] != bundleID("owner", ref) {
				t.Error("unbound payment")
			}
			debits++
			snap.Balance -= 30
			snap.Receipt = 1
			snap.Items[0].Owned = true
			snap.Owned = []emit.Ref{ref}
		case "/internal/v1/adapter/equipped":
			if body["slot"] != "colour" {
				t.Error("wrong slot")
			}
			snap.Equipped["colour"] = ref.GameRef
		default:
			t.Error(r.URL.Path)
		}
		json.NewEncoder(w).Encode(snap)
	}))
	defer serverHTTP.Close()
	s := &server{pointsStore: "test", baas: newBaasMap(), wallet: emit.Wallet{URL: serverHTTP.URL, Key: "k", Profile: emit.Profile{Game: "fall-guys", Namespace: "switch", Currency: "Kudos", Inventory: true, Shop: true, Redeem: true, Equip: true}}}
	s.baas.cache["session"] = "linked"
	g := &gwSession{s: s, account: "session"}
	if s.sellable(ref) {
		t.Fatal("missing content")
	}
	s.hasRow = func(table, id string) bool {
		return table == "currencies" && id == "kudos" || (table == "costumes_colour_schemes" || table == "rewards") && id == ref.GameRef || table == "sym_store_bundles" && id == cms.BundleID(ref.GameRef)
	}
	store, err := getStore(g, dto{"StoreId": "test"})
	if err != nil {
		t.Fatal(err)
	}
	offered := store["Sections"].([]any)[0].(dto)["Bundles"].([]any)[0].(dto)
	line := dto{"ItemId": "kudos", "Quantity": int64(30)}
	pay := dto{"$type": storeProtocol + "Commands.Purchase.ItemPaymentOption", "StoreId": "test", "StoreSectionId": rewardsSection, "StoreBundleId": offered["Id"], "Lines": []any{line}}
	cmd := dto{"Payment": pay}
	if _, err := configureLoadout(g, dto{"ColourSchemeId": ref.GameRef}); err == nil {
		t.Fatal("unowned equip")
	}
	for _, bad := range []dto{{}, {"Payment": dto{"$type": "IapPaymentOption"}}, {"Payment": dto{"Lines": []any{line, line}}}} {
		if _, err := purchaseBundle(g, bad); err == nil {
			t.Fatal("accepted unsupported payment")
		}
	}
	line["Quantity"] = int64(1)
	if _, err := purchaseBundle(g, cmd); err == nil {
		t.Fatal("wrong quote")
	}
	line["Quantity"] = int64(30)
	if _, err := purchaseBundle(&gwSession{s: s}, cmd); err == nil {
		t.Fatal("unlinked debit")
	}
	var schema *catapult.Schema
	if os.Getenv("FALL_GUYS_SCHEMA_DIR") != "" {
		schema, err = catapult.LoadSchema()
		if err != nil {
			t.Fatal(err)
		}
	}
	roundTrip := func(name string, m dto) dto {
		t.Helper()
		if schema == nil {
			return m
		}
		b, err := schema.Encode(name, m)
		if err != nil {
			t.Fatal(err)
		}
		out, err := schema.Decode(name, b)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) == 0 {
			t.Fatal("empty " + name)
		}
		return out
	}
	targets, err := storeTargets(g, dto{"ContentIds": []any{"unrelated"}})
	if err != nil {
		t.Fatal(err)
	}
	results := roundTrip(targetingProtocol+"TargetingResultsDto", targets)["TargetingResults"].([]any)
	if len(results) != 2 {
		t.Fatal("store settings missing")
	}
	for i, key := range []string{"settings_global.store_enabled", "settings_global.sym_store_enabled"} {
		row := results[i].(dto)
		if row["ContentReference"] != key || row["IsTargetMet"] != true {
			t.Fatal(row)
		}
	}
	roundTrip(storeProtocol+"Dtos.StoreDto", store)
	stores, err := getSymphonyStores(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	shop := roundTrip(symphony+"SymphonyStoresDto", stores)["Stores"].([]any)[0].(dto)
	front := shop["Storefronts"].([]any)[0].(dto)
	section := front["Sections"].([]any)[0].(dto)
	b := section["Bundles"].([]any)[0].(dto)
	price := b["PurchaseOption"].(dto)["Item"].(dto)
	if price["Id"] != "kudos" || price["Quantity"] != int64(30) || b["Cosmetics"].([]any)[0].(dto)["ContentId"] != ref.GameRef {
		t.Fatal("wrong Symphony offer")
	}
	p := dto{"$type": storeProtocol + "Commands.Purchase.SymphonyItemPaymentOption", "StoreId": shop["Id"], "StorefrontId": front["Id"], "SectionId": section["Id"], "BundleSlotId": b["BundleSlotId"], "BundleId": b["BundleId"], "Line": dto{"ItemId": "currencies.kudos", "Quantity": int64(30)}}
	for key, value := range (dto{"BundleId": "wrong", "StorefrontId": "foreign", "BundleSlotId": "wrong", "Line": dto{"ItemId": "currencies.kudos", "Quantity": int64(1)}}) {
		orig := p[key]
		p[key] = value
		if _, err := purchaseSymphony(g, dto{"Payment": p}); err == nil {
			t.Fatal(key)
		}
		p[key] = orig
	}
	p["Line"].(dto)["ItemId"] = "currencies.gems"
	if _, err := purchaseSymphony(g, dto{"Payment": p}); err == nil {
		t.Fatal("accepted premium payment")
	}
	p["Line"].(dto)["ItemId"] = "currencies.kudos"
	symcmd := roundTrip(storeProtocol+"Commands.Purchase.PurchaseSymphonyBundleCommand", dto{"Payment": p})
	for i := 0; i < 2; i++ {
		bought, err := purchaseSymphony(g, symcmd)
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(symphony+"SymphonyCompletedPurchaseDto", bought)
	}
	if debits != 1 || snap.Balance != 99 {
		t.Fatal("Symphony debit")
	}
	if stores, err := getSymphonyStores(g, nil); err != nil || len(stores) != 0 {
		t.Fatal("owned offer")
	}

	cmd = roundTrip(storeProtocol+"Commands.Purchase.PurchaseBundleCommand", cmd)
	for i := 0; i < 2; i++ {
		res, err := purchaseBundle(g, cmd)
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(storeProtocol+"Dtos.CompletedPurchaseDto", res)
	}
	if debits != 1 || snap.Balance != 99 {
		t.Fatal("duplicate debit")
	}
	inv, err := collection(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(player+"Cosmetics.CosmeticsCollectionDto", inv)
	if _, err = configureLoadout(g, dto{"ColourSchemeId": "costumes_colour_schemes." + ref.GameRef}); err != nil {
		t.Fatal(err)
	}
	outfit, err := loadout(&gwSession{s: s, account: "session"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	decoded := roundTrip(player+"Cosmetics.LoadoutDto", outfit)
	wheels, _ := decoded["SocialWheels"].([]any)
	if len(wheels) != 2 {
		t.Fatal("missing social wheels")
	}
	if decoded["ColourScheme"] == nil {
		t.Fatal("equip lost on reconnect")
	}
}

func TestShopMutationsRequireReply(t *testing.T) {
	handlers := gatewayHandlers()
	for _, name := range []string{storeProtocol + "Commands.Purchase.PurchaseBundleCommand", storeProtocol + "Commands.Purchase.PurchaseSymphonyBundleCommand", player + "Cosmetics.ConfigureLoadoutCommand"} {
		if handlers[name] == nil || !requiresConfirmation(name) {
			t.Fatal(name)
		}
	}
	if _, err := handlers[storeProtocol+"Commands.Purchase.PurchaseSymphonyBundleCommand"](nil, nil); err == nil {
		t.Fatal("unsupported purchase acknowledged")
	}
}

func TestSharedLayoutPrivateTransaction(t *testing.T) {
	it := emit.Ref{Slot: "colour", GameRef: cms.CaramelID, Price: 30}
	a, b := symphonyBundle("a", it), symphonyBundle("b", it)
	for _, key := range []string{"BundleId", "BundleSlotId"} {
		if a[key] != cms.BundleID(it.GameRef) || a[key] != b[key] {
			t.Fatal("layout must match shared CMS", key)
		}
	}
	id := bundleID("a", it)
	if id == bundleID("b", it) {
		t.Fatal("transaction shared between accounts")
	}
	it.Price++
	if id == bundleID("a", it) {
		t.Fatal("transaction shared between prices")
	}
}

func TestBasePreservesSelection(t *testing.T) {
	snap := emit.Snapshot{Base: []emit.Ref{{Slot: "colour", GameRef: "starter"}, {Slot: "pattern", GameRef: "default"}}, Equipped: map[string]string{"colour": "chosen"}}
	got := withDefaults(snap)
	if got.Equipped["colour"] != "chosen" || got.Equipped["pattern"] != "default" || len(snap.Equipped) != 1 {
		t.Fatal(got)
	}
}

func TestRewardsCatalogue(t *testing.T) {
	data, err := os.ReadFile("../../tools/rewards.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct{ Items []emit.Ref }
	if err = json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	s := server{hasRow: cms.HasRow}
	base := map[string]bool{}
	offers := 0
	for _, it := range catalog.Items {
		if !cms.HasRow(slots[it.Slot].table, it.GameRef) {
			t.Fatal("missing cosmetic", it)
		}
		if it.Price == 0 {
			base[it.Slot] = true
			continue
		}
		if !s.sellable(it) {
			t.Fatal("missing bundle", it)
		}
		offers++
	}
	if offers != 1 || len(base) != len(slots) {
		t.Fatal("incomplete catalogue")
	}
}
