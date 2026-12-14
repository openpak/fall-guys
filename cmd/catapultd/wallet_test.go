package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	emit "github.com/openpak/rewards-emit"
)

func TestWalletUsesSessionOwner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/internal/v1/adapter/inventory" || q.Get("namespace") != "switch" || q.Get("game") != "fall-guys" || r.Header.Get("X-Internal-Key") != "test" {
			t.Error("unexpected wallet request")
		}
		switch q.Get("subject") {
		case "owner":
			fmt.Fprint(w, `{"account":"linked","balance":129}`)
		case "large":
			fmt.Fprint(w, `{"account":"linked","balance":5000000000}`)
		case "unlinked":
			fmt.Fprint(w, `{"balance":100}`)
		case "down":
			http.Error(w, "down", 503)
		default:
			t.Error("unauthorized wallet lookup")
		}
	}))
	defer srv.Close()
	s := &server{baas: newBaasMap(), wallet: emit.Wallet{Profile: emit.Profile{Game: "fall-guys", Namespace: "switch", Inventory: true}, URL: srv.URL, Key: "test"}}
	for account, want := range map[string]int64{"": 0, "missing": 0, "owner": 129, "large": 2147483647, "unlinked": 0, "down": 0} {
		if account != "missing" {
			s.baas.cache[account] = account
		}
		got, err := getWallet(&gwSession{s: s, account: account}, map[string]any{"subject": "other"})
		if err != nil || got["Kudos"] != want || got["GemsPurchased"] != int64(0) {
			t.Errorf("%q: %v %v", account, got, err)
		}
	}
}
