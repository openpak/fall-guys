package cms

// The catalogue is shared by every account. The gateway separately binds
// each transaction to the current wallet and price.
const (
	StoreID      = "primary"
	StorefrontID = "openpak_cosmetics"
	SectionID    = "openpak_rewards"
	CaramelID    = "colour_generic_002"
)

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
}
