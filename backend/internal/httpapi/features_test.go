package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestFeatures: a switch reads its default until a steward flips it, a
// house that is not a steward cannot, and a switched-off feature's guard
// answers 404 as if the route were never built.
func TestFeatures(t *testing.T) {
	srv, _, steward, house := newVillage(t)
	code, _, list := house.do("GET", "/api/features", nil)
	offered := 0
	for _, f := range Features {
		if !f.Parked {
			offered++
		}
	}
	if code != 200 || len(list) != offered {
		t.Fatalf("list: %d %v", code, list)
	}
	for _, f := range list {
		if f["key"] == "dues" && f["on"] != false {
			t.Fatalf("dues is off by default: %v", f)
		}
	}
	if c, _, _ := house.do("PUT", "/api/features/dues", map[string]any{"on": true}); c != 403 {
		t.Fatalf("a house that is not a steward flipped a switch: %d", c)
	}
	if c, _, _ := steward.do("PUT", "/api/features/nope", map[string]any{"on": true}); c != 404 {
		t.Fatalf("an unknown switch: %d", c)
	}
	if c, _, _ := steward.do("PUT", "/api/features/dues", map[string]any{"on": true}); c != 200 {
		t.Fatalf("the steward flips dues: %d", c)
	}
	if !srv.feature(t.Context(), "dues") {
		t.Fatal("dues stayed off after the steward switched it on")
	}
	rec := httptest.NewRecorder()
	srv.requireFeature("roster", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 404 {
		t.Fatalf("a switched-off feature answered %d", rec.Code)
	}
	if !srv.offKinds(t.Context())["camp"] {
		t.Fatal("camp is off in a new village, so its push kind is off too")
	}
}

// switchOn: the steward flips one switch on, as the settings page does. A new
// village has only the defaults, and most are off.
func switchOn(t *testing.T, steward *client, key string) {
	t.Helper()
	code, _, _ := steward.do("PUT", "/api/features/"+key, map[string]any{"on": true})
	steward.must(200, code, "switch "+key+" on")
}

// unpark lifts a parked switch for one test, so a parked room's own tests
// still run against its code; the switch is then off, as any other.
func unpark(t *testing.T, key string) {
	t.Helper()
	for i := range Features {
		if Features[i].Key == key && Features[i].Parked {
			Features[i].Parked = false
			t.Cleanup(func() { Features[i].Parked = true })
		}
	}
}

// TestParkedSwitch: the Market's wishlist is parked — absent in every
// village, its routes 404, its tools and its push kind gone — and no steward
// is offered the switch or can flip it, a row in the table included.
func TestParkedSwitch(t *testing.T) {
	srv, _, steward, volk := newVillage(t)
	if code, _, _ := steward.do("PUT", "/api/features/buys", map[string]any{"on": true}); code != 404 {
		t.Fatalf("a parked switch flipped: %d", code)
	}
	srv.st.Exec(t.Context(), `INSERT INTO features(key, enabled) VALUES ('buys', 1)`)
	_, _, list := steward.do("GET", "/api/features", nil)
	for _, f := range list {
		if f["key"] == "buys" {
			t.Fatalf("a parked switch listed: %v", f)
		}
	}
	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/buys"}, {"POST", "/api/buys"}, {"PUT", "/api/buys/1"}, {"DELETE", "/api/buys/1"},
	} {
		if code, _, _ := volk.do(rt.method, rt.path, map[string]any{"text": "x"}); code != 404 {
			t.Fatalf("%s %s parked: %d", rt.method, rt.path, code)
		}
	}
	_, obj, _ := volk.do("GET", "/api/me/prefs", nil)
	if strings.Contains(fmt.Sprint(obj["kinds"]), "buys") {
		t.Fatalf("prefs offer a parked kind: %v", obj["kinds"])
	}
	key, _ := mintKey(t, volk, "agent")
	_, out := rpc(t, srv, key, "tools/list", nil)
	for _, x := range out["result"].(map[string]any)["tools"].([]any) {
		if n := x.(map[string]any)["name"].(string); strings.HasSuffix(n, "_buys") || strings.HasSuffix(n, "_buy") {
			t.Fatalf("%s listed while parked", n)
		}
	}
}

// TestCampSwitch: in a new village the campground is absent — its routes are
// 404s, its MCP tools are neither listed nor callable, its push kind is not
// offered — and the steward's switch brings all three back. A house's own
// choice about the kind waits for it while it is off.
func TestCampSwitch(t *testing.T) {
	srv, fake, steward, volk := newVillage(t)
	steward.must(204, first(steward.do("POST", "/api/push/subscribe", map[string]any{"endpoint": "https://push.example/s", "lang": "sl", "keys": map[string]any{"p256dh": "p", "auth": "a"}})), "subscribe")
	// Nothing of a switched-off kind rings, whoever sends it; a kind that is
	// on still does.
	srv.notify("camp", 0, func(string) Payload { return Payload{Title: "camp"} })
	srv.notify("posts", 0, func(string) Payload { return Payload{Title: "posts"} })
	waitFor(t, 1, fake)
	fake.mu.Lock()
	sent := string(fake.payloads[0])
	fake.mu.Unlock()
	if !strings.Contains(sent, `"posts"`) {
		t.Fatalf("the send that went out: %s", sent)
	}
	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/camp"}, {"POST", "/api/camp"}, {"PUT", "/api/camp/1"}, {"DELETE", "/api/camp/1"},
	} {
		if code, _, _ := volk.do(rt.method, rt.path, map[string]any{}); code != 404 {
			t.Fatalf("%s %s with camp off: %d", rt.method, rt.path, code)
		}
	}
	key, _ := mintKey(t, volk, "agent")
	listed := func() map[string]bool {
		_, out := rpc(t, srv, key, "tools/list", nil)
		names := map[string]bool{}
		for _, x := range out["result"].(map[string]any)["tools"].([]any) {
			names[x.(map[string]any)["name"].(string)] = true
		}
		return names
	}
	for _, name := range []string{"list_camp", "create_camp", "update_camp"} {
		if listed()[name] {
			t.Fatalf("%s listed with camp off", name)
		}
	}
	if _, out := rpc(t, srv, key, "tools/call", map[string]any{"name": "list_camp"}); out["error"] == nil {
		t.Fatalf("list_camp answered with camp off: %v", out)
	}
	kinds := func() string {
		_, obj, _ := volk.do("GET", "/api/me/prefs", nil)
		return fmt.Sprint(obj["kinds"])
	}
	if strings.Contains(kinds(), "camp") {
		t.Fatalf("prefs offer camp while it is off: %s", kinds())
	}

	// The house muted camp while it was on; the switch goes off, the house
	// saves its other choices, the switch comes back: the mute is still there.
	// The same for a steward's village-wide mute, and its who stays with it.
	switchOn(t, steward, "camp")
	volk.must(204, first(volk.do("PUT", "/api/me/prefs", map[string]any{"off": []string{"camp"}})), "mute camp")
	steward.must(204, first(steward.do("PUT", "/api/prefs/global", map[string]any{"off": []string{"camp"}})), "mute camp for the village")
	steward.must(200, first(steward.do("PUT", "/api/features/camp", map[string]any{"on": false})), "camp off")
	_, obj, _ := volk.do("GET", "/api/me/prefs", nil)
	if fmt.Sprint(obj["off"], obj["global_off"], obj["global_detail"]) != "[] [] []" {
		t.Fatalf("a switched-off kind still shows in prefs: %v", obj)
	}
	volk.must(204, first(volk.do("PUT", "/api/me/prefs", map[string]any{"off": []string{"needs"}})), "mute needs")
	steward.must(204, first(steward.do("PUT", "/api/prefs/global", map[string]any{"off": []string{"needs"}})), "mute needs for the village")
	switchOn(t, steward, "camp")
	_, obj, _ = volk.do("GET", "/api/me/prefs", nil)
	if off := fmt.Sprint(obj["off"]); !strings.Contains(off, "camp") || !strings.Contains(off, "needs") {
		t.Fatalf("a house's camp mute did not survive the switch: %s", off)
	}
	if goff := fmt.Sprint(obj["global_off"], obj["global_detail"]); !strings.Contains(goff, "camp") || !strings.Contains(goff, "needs") || !strings.Contains(goff, "set_by:S") {
		t.Fatalf("the village-wide camp mute did not survive the switch: %s", goff)
	}

	if !strings.Contains(kinds(), "camp") {
		t.Fatalf("prefs lack camp while it is on: %s", kinds())
	}
	for _, name := range []string{"list_camp", "create_camp", "update_camp"} {
		if !listed()[name] {
			t.Fatalf("%s missing with camp on", name)
		}
	}
	if code, _, _ := volk.do("GET", "/api/camp", nil); code != 200 {
		t.Fatalf("GET /api/camp with camp on: %d", code)
	}
}

// TestCelestialSwitch: the sky is on in a new village, with no row behind
// it. Off, it is absent — the list, its threads and a comment's delete are
// 404s, list_almanac is neither listed nor callable, and no year is written,
// so nothing asks ARSO for a place — and nothing is deleted: back on, the
// rows and their comments are there, and the next round writes the missing
// year.
func TestCelestialSwitch(t *testing.T) {
	srv, _, steward, volk := newVillage(t)
	srv.cfg.WeatherCoords = "45.6458,14.8496"
	ctx := t.Context()
	if !srv.feature(ctx, "celestial") {
		t.Fatal("the sky is off in a new village")
	}
	if row, _ := srv.st.One(ctx, `SELECT 1 FROM features WHERE key='celestial'`); row != nil {
		t.Fatal("the sky's default needs a row")
	}
	srv.fillSky(ctx)
	_, _, rows := volk.do("GET", "/api/almanac", nil)
	moon := ""
	for _, r := range rows {
		if r["kind"] == "full_moon" {
			moon = itoa(r["id"].(float64))
			break
		}
	}
	if moon == "" {
		t.Fatalf("no full moon listed: %v", rows)
	}
	_, c, _ := volk.do("POST", "/api/threads/almanac/"+moon, map[string]any{"body": "Lepa luna"})
	comment := itoa(c["id"].(float64))
	key, _ := mintKey(t, volk, "agent")
	listed := func() bool {
		_, out := rpc(t, srv, key, "tools/list", nil)
		for _, x := range out["result"].(map[string]any)["tools"].([]any) {
			if x.(map[string]any)["name"] == "list_almanac" {
				return true
			}
		}
		return false
	}
	if !listed() {
		t.Fatal("list_almanac missing with the sky on")
	}

	steward.must(200, first(steward.do("PUT", "/api/features/celestial", map[string]any{"on": false})), "sky off")
	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/almanac"}, {"GET", "/api/threads/almanac/" + moon}, {"POST", "/api/threads/almanac/" + moon}, {"DELETE", "/api/comments/" + comment},
	} {
		if code, _, _ := volk.do(rt.method, rt.path, map[string]any{"body": "x"}); code != 404 {
			t.Fatalf("%s %s with the sky off: %d", rt.method, rt.path, code)
		}
	}
	if code, _, _ := volk.do("GET", "/api/threads/event/1", nil); code != 200 {
		t.Fatalf("an event's thread went with the sky: %d", code)
	}
	if listed() {
		t.Fatal("list_almanac listed with the sky off")
	}
	if _, out := rpc(t, srv, key, "tools/call", map[string]any{"name": "list_almanac"}); out["error"] == nil {
		t.Fatalf("list_almanac answered with the sky off: %v", out)
	}
	srv.now = func() time.Time { return time.Date(2028, 1, 10, 10, 0, 0, 0, time.Local) }
	srv.fillSky(ctx)
	if row, _ := srv.st.One(ctx, `SELECT count(*) AS n FROM almanac WHERE starts_at LIKE '2028-%'`); row["n"].(int64) != 0 {
		t.Fatal("a year written with the sky off")
	}
	if code, obj, _ := steward.do("GET", "/api/export", nil); code != 200 || len(obj["almanac"].([]any)) == 0 || !strings.Contains(fmt.Sprint(obj["comments"]), "Lepa luna") {
		t.Fatalf("the export lost the sky while it was off: %d", code)
	}

	switchOn(t, steward, "celestial")
	srv.fillSky(ctx)
	if row, _ := srv.st.One(ctx, `SELECT count(*) AS n FROM almanac WHERE starts_at LIKE '2028-%'`); row["n"].(int64) == 0 {
		t.Fatal("the year missed while off was not written when the sky came back")
	}
	if !listed() {
		t.Fatal("list_almanac missing with the sky back on")
	}
	_, _, thread := volk.do("GET", "/api/threads/almanac/"+moon, nil)
	if len(thread) != 1 || thread[0]["body"] != "Lepa luna" {
		t.Fatalf("the moon's thread did not wait for the switch: %v", thread)
	}
	if code, _, _ := volk.do("GET", "/api/almanac", nil); code != 200 {
		t.Fatalf("GET /api/almanac with the sky back on: %d", code)
	}
}

func first(code int, _ map[string]any, _ []map[string]any) int { return code }
