package cms

import (
	"encoding/json"
	"os"
	"strings"
)

// The catalogue is shared by every account. The gateway separately binds
// each transaction to the current wallet and price.
const (
	StoreID      = "primary"
	StorefrontID = "openpak_cosmetics"
	SectionID    = "openpak_rewards"
	CaramelID    = "colour_generic_002"
)

// CatalogItem mirrors an entry in an OpenPak Rewards import JSON file.
type CatalogItem struct {
	Slot        string `json:"slot"`
	GameRef     string `json:"game_ref"`
	Name        string `json:"name"`
	Origin      string `json:"origin"`
	Rarity      string `json:"rarity"`
	Deliverable bool   `json:"deliverable"`
	Price       int64  `json:"price"`
}

type catalogFile struct {
	Items []CatalogItem `json:"items"`
}

type slotSpec struct {
	table string
	desc  string
}

var catalogSlots = map[string]slotSpec{
	"colour":    {"costumes_colour_schemes", "colour_description"},
	"pattern":   {"costumes_patterns", "pattern_description"},
	"faceplate": {"costumes_faceplates", "faceplate_description"},
	"upper":     {"costumes_upper", "upper_description"},
	"lower":     {"costumes_lower", "lower_description"},
}

var validRarities = map[string]bool{
	"common":    true,
	"rare":      true,
	"epic":      true,
	"legendary": true,
}

// LoadCatalog loads additional deliverable cosmetic items from a Rewards import JSON
// file and invalidates the cached CMS document. Call before Version or Document so the
// advertised content version matches the served document.
func LoadCatalog(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var parsed catalogFile
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return err
	}
	mu.Lock()
	catalog = append([]CatalogItem(nil), parsed.Items...)
	built = false
	body = nil
	version = ""
	ids = nil
	mu.Unlock()
	return nil
}

func resetCatalog() {
	mu.Lock()
	catalog = nil
	built = false
	body = nil
	version = ""
	ids = nil
	mu.Unlock()
}

func BundleID(ref string) string { return "openpak_" + ref }

func item(id, name string) row {
	return row{"id": id, "name": name, "rarity": "common", "icon": id}
}

func addShop(doc map[string][]row) {
	doc["localised_strings"] = append(doc["localised_strings"],
		str("play", "Play"), str("gameplay_loop_play", "Play"), str("gameplay_loop_customize", "Customise"), str("gameplay_loop_unlock", "Unlock"),
		str("coming_soon", "No offers available"), str("openpak_rewards", "OpenPak Rewards"), str("common", "Common"),
		str("currency_kudos", "Kudos"), str("caramel", "Caramel"), str("starter", "Starter"), str("colour_description", "A colour scheme for your bean"),
		str("points", "OpenPak Rewards points only"), str("sym_store_earn_more_kudos", "Earn points with OpenPak Rewards"),
		str("buy", "Buy"), str("hold", "Hold to buy"), str("confirm_purchase", "Confirm purchase"), str("cancel", "Cancel"),
		str("back", "Back"), str("ok", "OK"), str("owned", "Owned"), str("timers", "Timers"), str("support_returns", "Support"),
		str("store_canceled_error_title", "Purchase cancelled"), str("store_canceled_error_body", "Check your balance and inventory before trying again."),
		str("customiser_landingpage_instruction", "Customise your bean"), str("outfits", "Outfits"), str("theatrics", "Theatrics"), str("interface", "Interface"),
		str("colour", "Colour"), str("pattern", "Pattern"), str("faceplate", "Faceplate"), str("upper", "Upper"), str("lower", "Lower"),
		str("select", "Select"), str("confirm", "Confirm"), str("random", "Random"), str("customizer_confirm_header", "Save changes"),
		str("customizer_confirm_message_outfit", "Save this outfit?"), str("graphics_settings_discard", "Discard"), str("graphics_settings_save", "Save"),
		str("request_error", "Request failed"), str("request_error_save_config", "Could not save your outfit. Please try again."))
	doc["settings_store"] = []row{{"id": "singleton", "store_jitter_time": 1, "min_time_between_requests": 15, "purchase_hold_duration": 1}}
	doc["rarities"] = []row{{"id": "common", "name": "common", "level": 1}}
	doc["currencies"] = []row{item("kudos", "currency_kudos")}
	doc["costumes_upper"] = []row{item("top_none_01", "starter")}
	doc["costumes_lower"] = []row{item("bottom_none_01", "starter")}
	doc["costumes_faceplates"] = []row{item("face_generic_001", "starter")}
	doc["costumes_patterns"] = []row{item("pattern_generic_001", "starter")}
	doc["costumes_colour_schemes"] = []row{item("colour_generic_001", "starter"), item(CaramelID, "caramel")}
	doc["rewards"] = []row{{"id": CaramelID, "contents": row{"type": "Direct", "items": []row{{"group_id": "costumes_colour_schemes", "item_id": CaramelID, "quantity": 1}}}}}
	doc["sym_stores"] = []row{{"id": StoreID, "unfocused_storefront_opacity": 0.5, "switch_store_strings": row{"iap_disclaimer_text": "points", "iap_purchase_button_text": "buy", "normal_purchase_button_text": "buy", "hold_purchase_button_text": "hold"}}}
	doc["sym_storefronts"] = []row{{"id": StorefrontID, "name": "openpak_rewards", "quick_access_name": "openpak_rewards", "quick_access_icon": "store", "show_main_store": true}}
	doc["sym_store_sections"] = []row{{"id": SectionID, "name": "openpak_rewards", "section_height": 2, "order_preference": 1, "bundle_slots": []row{{"bundle_slot": BundleID(CaramelID), "layout": row{"tile_width": 2, "tile_height": 2}}}}}
	doc["sym_store_bundles"] = []row{{"id": BundleID(CaramelID), "display_name": "caramel", "bundle_description": "colour_description", "bundle_type_subtitle": "caramel", "rarity": "common", "has_stock": true, "bundle_type": row{"bundle_type": "Default", "bundle_options": []row{}}}}
	if len(catalog) > 0 {
		applyCatalog(doc, catalog)
	}
}

func applyCatalog(doc map[string][]row, items []CatalogItem) {
	doc["localised_strings"] = append(doc["localised_strings"],
		str("rare", "Rare"), str("epic", "Epic"), str("legendary", "Legendary"),
		str("pattern_description", "A pattern for your bean"),
		str("faceplate_description", "A faceplate for your bean"),
		str("upper_description", "An upper costume for your bean"),
		str("lower_description", "A lower costume for your bean"))
	doc["rarities"] = append(doc["rarities"],
		row{"id": "rare", "name": "rare", "level": 2},
		row{"id": "epic", "name": "epic", "level": 3},
		row{"id": "legendary", "name": "legendary", "level": 4})

	seen := map[[2]string]bool{}
	for table, rows := range doc {
		for _, r := range rows {
			if id, ok := r["id"].(string); ok && id != "" {
				seen[[2]string{table, id}] = true
			}
		}
	}
	bundleSlots, _ := doc["sym_store_sections"][0]["bundle_slots"].([]row)
	for _, it := range items {
		if !it.Deliverable {
			continue
		}
		ref := strings.TrimSpace(it.GameRef)
		if ref == "" {
			continue
		}
		spec, ok := catalogSlots[it.Slot]
		if !ok {
			continue
		}
		isStore := it.Origin == "store" && it.Price > 0
		isBase := it.Origin == "base"
		if !isStore && !isBase {
			continue
		}
		rarity := it.Rarity
		if !validRarities[rarity] {
			rarity = "common"
		}
		nameKey := "starter"
		if isStore {
			nameKey = "op_" + ref
			if !seen[[2]string{"localised_strings", nameKey}] {
				label := strings.TrimSpace(it.Name)
				if label == "" {
					label = ref
				}
				doc["localised_strings"] = append(doc["localised_strings"], str(nameKey, label))
				seen[[2]string{"localised_strings", nameKey}] = true
			}
		}
		if !seen[[2]string{spec.table, ref}] {
			doc[spec.table] = append(doc[spec.table], row{"id": ref, "name": nameKey, "rarity": rarity, "icon": ref})
			seen[[2]string{spec.table, ref}] = true
		}
		if !isStore {
			continue
		}
		if !seen[[2]string{"rewards", ref}] {
			doc["rewards"] = append(doc["rewards"], row{
				"id": ref,
				"contents": row{
					"type":  "Direct",
					"items": []row{{"group_id": spec.table, "item_id": ref, "quantity": 1}},
				},
			})
			seen[[2]string{"rewards", ref}] = true
		}
		bid := BundleID(ref)
		if !seen[[2]string{"sym_store_bundles", bid}] {
			bundleSlots = append(bundleSlots, row{"bundle_slot": bid, "layout": row{"tile_width": 2, "tile_height": 2}})
			doc["sym_store_bundles"] = append(doc["sym_store_bundles"], row{
				"id":                   bid,
				"display_name":         nameKey,
				"bundle_description":   spec.desc,
				"bundle_type_subtitle": it.Slot,
				"rarity":               rarity,
				"has_stock":            true,
				"bundle_type":          row{"bundle_type": "Default", "bundle_options": []row{}},
			})
			seen[[2]string{"sym_store_bundles", bid}] = true
		}
	}
	doc["sym_store_sections"][0]["bundle_slots"] = bundleSlots
}
