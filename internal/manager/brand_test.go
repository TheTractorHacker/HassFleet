package manager

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func testPicture(t *testing.T, kind string, w, h int) []byte {
	t.Helper()
	pic := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			pic.Set(x, y, color.NRGBA{R: 200, G: uint8(x), B: uint8(y), A: 255})
		}
	}
	var b bytes.Buffer
	var err error
	switch kind {
	case "jpeg":
		err = jpeg.Encode(&b, pic, nil)
	case "gif":
		err = gif.Encode(&b, pic, nil)
	default:
		err = png.Encode(&b, pic)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCleanLogo(t *testing.T) {
	for _, kind := range []string{"png", "jpeg"} {
		out, err := cleanLogo(testPicture(t, kind, 200, 60))
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		c, err := png.DecodeConfig(bytes.NewReader(out))
		if err != nil || c.Width != 200 || c.Height != 60 {
			t.Errorf("%s: written as %v %v", kind, c, err)
		}
		if again, err := cleanLogo(out); err != nil || !bytes.Equal(again, out) {
			t.Errorf("%s: cleaning twice changes it (%v)", kind, err)
		}
	}
	// What follows the picture is not kept.
	out, err := cleanLogo(append(testPicture(t, "png", 64, 64), []byte("<script>alert(1)</script>")...))
	if err != nil || bytes.Contains(out, []byte("<script>")) {
		t.Errorf("trailing data: %v", err)
	}
	// A header that claims a huge picture is refused before it is unpacked.
	huge := testPicture(t, "png", 1025, 40)
	for name, raw := range map[string][]byte{
		"gif": testPicture(t, "gif", 64, 64), "svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "text": []byte("hello"), "empty": nil,
		"too wide": huge, "too small": testPicture(t, "png", 31, 64), "cut off": testPicture(t, "png", 100, 100)[:60],
		"too big a file": make([]byte, maxLogoUpload+1),
	} {
		if _, err := cleanLogo(raw); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
}

func TestCleanBrand(t *testing.T) {
	b, err := cleanBrand(Brand{Name: "  Acme\r\n IT\u202e  ", Accent: "#AA0033", SupportPhone: "+31 (0)20 123 45 67", SupportEmail: "help@acme.example", HideName: true})
	if err != nil || b.Name != "Acme IT" || b.Accent != "#aa0033" || b.HideName {
		t.Errorf("%+v %v", b, err)
	}
	if b, err = cleanBrand(Brand{Name: "HassFleet"}); err != nil || !b.isZero() {
		t.Errorf("the product's own name: %+v %v", b, err)
	}
	for _, bad := range []Brand{
		{Name: strings.Repeat("é", 41)}, {Accent: "red"}, {Accent: "#fff"}, {Accent: "#ffffff;}body{display:none"}, {SupportPhone: "call me"},
		{SupportPhone: "((( )))"}, {SupportEmail: "not an address"}, {SupportEmail: "Acme <help@acme.example>"}, {SupportName: strings.Repeat("a", 61)},
		{Logo: []byte("<svg/>")},
	} {
		if _, err := cleanBrand(bad); err == nil {
			t.Errorf("taken: %+v", bad)
		}
	}
}

// Text on a brand colour, and coloured text on every surface, reads for any
// colour.
func TestBrandContrast(t *testing.T) {
	var all, some []colour
	steps := []int{0, 0x33, 0x66, 0x77, 0x80, 0x99, 0xcc, 0xff}
	for _, r := range steps {
		for _, g := range steps {
			for _, b := range steps {
				all = append(all, colour{float64(r), float64(g), float64(b)})
			}
		}
	}
	for _, s := range []string{"#000000", "#ffffff", "#fafafa", "#101e24", "#1c1c1c", "#03a9f4", "#ffd60a", "#b00020", "#777777", "#00ff00", "#001e4a"} {
		c, _ := parseColour(s)
		some = append(some, c)
	}
	// check looks at every pair of a palette that is shown together. A variable
	// that a palette leaves out is the standard one of app.css.
	check := func(name, mode string, p palette) {
		need := func(text, bg string, min float64) {
			value := func(v string) (colour, bool) {
				if !strings.HasPrefix(v, "--") {
					return parseColour(v)
				}
				return parseColour(p[v])
			}
			if (strings.HasPrefix(text, "--") && p[text] == "") || (strings.HasPrefix(bg, "--") && p[bg] == "") {
				return
			}
			x, ok1 := value(text)
			y, ok2 := value(bg)
			if !ok1 || !ok2 || contrast(x, y) < min {
				t.Fatalf("%s %s: %s %s on %s %s is %.2f", mode, name, text, p[text], bg, p[bg], contrast(x, y))
			}
		}
		surfaces := []string{"#ffffff", "#f2f3f4"}
		if mode == "dark" {
			surfaces = []string{"#1c1c1c", "#111111", "#282828"}
		}
		for _, s := range surfaces {
			need("--link", s, 4.5)
			need("--mark-text", s, 4.5)
			need("--mark-line", s, 3)
			// A filled mark, such as a selected pill, is seen as a shape.
			need("--mark", s, 1.2)
		}
		// The search field and a hovered page are seen in the header.
		need("--head-fill", "--head", 1.07)
		need("--on-primary", "--primary", 4.5)
		need("--on-accent", "--accent", 4.5)
		need("--head-text", "--head", 4.5)
		need("--head-strong", "--head", 4.5)
		need("--head-strong", "--head-fill", 4.5)
		need("--head-hint", "--head-fill", 4.5)
		need("--head-sel-text", "--head-sel", 4.5)
		need("--head-sel-badge-text", "--head-sel-badge", 4.5)
		need("--on-badge", "--badge", 4.5)
		need("--on-mark", "--mark", 4.5)
		need("--on-mark-line", "--mark-line", 4.5)
		// The selected page and the counts are seen on the header.
		head := p["--head"]
		if head == "" {
			head = map[string]string{"light": stdHead, "dark": stdHeadDark}[mode]
		}
		for _, k := range []string{"--head-sel", "--badge", "--accent"} {
			if p[k] != "" {
				need(k, head, 1.3)
			}
		}
	}
	both := func(c brandColours, name string) {
		light, dark := brandPalettes(c)
		check(name, "light", light)
		check(name, "dark", dark)
		if len(light) != len(dark) {
			t.Fatalf("%s: light and dark set other variables", name)
		}
		for k := range light {
			if _, ok := dark[k]; !ok || !slices.Contains(paletteNames, k) {
				t.Fatalf("%s: %s is not in dark or not written", name, k)
			}
		}
	}
	for _, c := range all {
		both(brandColours{main: &c}, "main "+c.hex())
		both(brandColours{head: &c}, "header "+c.hex())
		both(brandColours{highlight: &c}, "highlight "+c.hex())
	}
	for _, m := range some {
		for _, h := range some {
			both(brandColours{main: &m, head: &h}, "main "+m.hex()+" header "+h.hex())
			both(brandColours{main: &m, highlight: &h}, "main "+m.hex()+" highlight "+h.hex())
			both(brandColours{head: &m, highlight: &h}, "header "+m.hex()+" highlight "+h.hex())
			for _, x := range some {
				both(brandColours{main: &m, head: &h, highlight: &x}, "main "+m.hex()+" header "+h.hex()+" highlight "+x.hex())
			}
		}
	}
}

// The standard colours brand.go works with are those of app.css.
func TestBrandStandardColours(t *testing.T) {
	raw, err := webFS.ReadFile("web/app.css")
	if err != nil {
		t.Fatal(err)
	}
	light, dark, ok := strings.Cut(string(raw), ":root[data-theme=dark]")
	if !ok {
		t.Fatal("no dark block")
	}
	for name, want := range map[string]string{"--head": stdHead, "--primary": stdPrimary} {
		if !strings.Contains(light, name+": "+want+";") {
			t.Errorf("light %s is not %s", name, want)
		}
	}
	for name, want := range map[string]string{"--head": stdHeadDark, "--primary": stdPrimaryDark} {
		if !strings.Contains(dark, name+": "+want+";") {
			t.Errorf("dark %s is not %s", name, want)
		}
	}
}

// Choosing the standard header colour looks as choosing none: the variables of
// app.css, the preview's and the script's are those brand.go works out.
func TestBrandStandardHeader(t *testing.T) {
	css, err := webFS.ReadFile("web/app.css")
	if err != nil {
		t.Fatal(err)
	}
	light, _, _ := strings.Cut(string(css), "@media (prefers-color-scheme: dark)")
	_, preview, ok := strings.Cut(string(css), ".bp.light {")
	if !ok {
		t.Fatal("no preview block")
	}
	preview, _, _ = strings.Cut(preview, "}")
	head, _ := parseColour(stdHead)
	p := lightPalette(brandColours{head: &head})
	for _, k := range paletteNames {
		v, ok := p[k]
		if !ok || k == "--badge" || k == "--on-badge" { // those follow the accent
			continue
		}
		if !strings.Contains(light, k+": "+v+";") {
			t.Errorf("app.css: %s is not %s", k, v)
		}
		if k != "--head-fill" && k != "--head-hint" && !strings.Contains(preview, k+": "+v+";") {
			t.Errorf("preview: %s is not %s", k, v)
		}
	}
	if r := contrast(white, head); r < 4.5 {
		t.Errorf("white on the standard header: %.2f", r)
	}
	js, err := webFS.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if want := `STD_HEAD = "` + stdHead + `", STD_MAIN = "` + stdPrimary + `"`; !strings.Contains(string(js), want) {
		t.Errorf("app.js lacks %s", want)
	}
}

// A white highlight is not seen on a white card: the page then uses the main
// colour for its marks, and the preview says so.
func TestBrandUnseenHighlight(t *testing.T) {
	b := Brand{Highlight: "#ffffff"}
	light, dark := brandPalettes(b.colours())
	if light["--mark"] != stdPrimary || dark["--mark"] != "#ffffff" {
		t.Errorf("marks: %s, %s", light["--mark"], dark["--mark"])
	}
	if notes := strings.Join(colourNotes(b.colours(), light, dark), " "); !strings.Contains(notes, "light mode") {
		t.Errorf("notes: %s", notes)
	}
}

// A picture with a mark of w by h in the middle of a transparent 200 by 100.
func paddedPicture(t *testing.T, w, h int) []byte {
	t.Helper()
	pic := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for x := range w {
		for y := range h {
			pic.SetNRGBA(50+x, 30+y, color.NRGBA{R: 200, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, pic); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// A logo with room around it is served without it, also one that was stored
// before, and brand.json is left as it is.
func TestLogoMargins(t *testing.T) {
	size := func(raw []byte) image.Point {
		c, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		return image.Pt(c.Width, c.Height)
	}
	// Smaller than a logo may be: it must still load, here and in an older
	// HassFleet, so it is never stored like that.
	for _, mark := range []image.Point{{80, 40}, {20, 10}} {
		logo, err := cleanLogo(paddedPicture(t, mark.X, mark.Y))
		if err != nil {
			t.Fatal(err)
		}
		m := newTestManager(t)
		file := filepath.Join(m.cfg.DataDir, fileBrand)
		if err := writeBrand(m.cfg.DataDir, Brand{Logo: logo}); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		s := newBrandState(loadBrand(m.cfg.DataDir))
		m.brand.Store(s)
		if !bytes.Equal(s.Logo, logo) || size(s.shown) != mark {
			t.Fatalf("%v: stored changed %v, served %v", mark, !bytes.Equal(s.Logo, logo), size(s.shown))
		}
		// The address is by what is served, so that no browser keeps the old one.
		if s.logoURL() != "brand/logo.png?v="+shortHash(s.shown) || s.logoHash == shortHash(logo) {
			t.Errorf("%v: address %s", mark, s.logoURL())
		}
		w := httptest.NewRecorder()
		m.serveBrandLogo(w, httptest.NewRequest("GET", "/"+s.logoURL(), nil))
		if !bytes.Equal(w.Body.Bytes(), s.shown) || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%v: served %d bytes, %v", mark, w.Body.Len(), w.Header())
		}
		after, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(after, before) {
			t.Errorf("%v: brand.json rewritten (%v)", mark, err)
		}
	}
	// Nothing to leave out, or nothing to keep: as stored.
	for name, raw := range map[string][]byte{"full": testPicture(t, "png", 64, 64), "empty": paddedPicture(t, 0, 0), "damaged": []byte("x")} {
		if !bytes.Equal(trimLogo(raw), raw) {
			t.Errorf("%s: changed", name)
		}
	}
}

// The header and highlight colours, the words of the sign-in page and the
// support contact on it.
func TestBrandSigninPage(t *testing.T) {
	c := newCustomers(t)
	state := func(u *User) (brand map[string]any) {
		var out struct{ Brand map[string]any }
		if err := json.Unmarshal(c.as(u, "GET", "/api/state", "").Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Brand
	}
	put := func(v map[string]any) {
		t.Helper()
		if w := c.as(c.boss, "PUT", "/api/settings/brand", brandBody(v)); w.Code != 200 {
			t.Fatalf("set: %d %s", w.Code, w.Body)
		}
	}
	if b := state(nil); b["headline"] != stdHeadline || b["welcome"] != stdWelcome || b["support"] != nil {
		t.Errorf("standard: %v", b)
	}

	// The contact is on the sign-in page once there is one, until switched off.
	put(map[string]any{"support_email": "help@acme.example", "headline": " <b>Hello</b>\u202e\r\n there ", "welcome": stdWelcome})
	b := state(nil)
	if b["headline"] != "<b>Hello</b> there" || b["welcome"] != stdWelcome || b["support"].(map[string]any)["email"] != "help@acme.example" {
		t.Errorf("set: %v", b)
	}
	if got := c.m.theBrand().Welcome; got != "" {
		t.Errorf("the standard line is kept as %q", got)
	}
	if page := c.as(nil, "GET", "/", "").Body.String(); strings.Contains(page, "Hello") || strings.Contains(page, "help@acme.example") {
		t.Errorf("page: %s", page)
	}
	put(map[string]any{"support_email": "help@acme.example", "signin_support": false})
	if b := state(nil); b["support"] != nil {
		t.Errorf("hidden: %v", b)
	}
	if body := c.as(nil, "GET", "/api/state", "").Body.String(); strings.Contains(body, "help@acme.example") {
		t.Errorf("hidden: %s", body)
	}
	if body := c.as(c.anna, "GET", "/api/state", "").Body.String(); !strings.Contains(body, "help@acme.example") {
		t.Errorf("customer: %s", body)
	}
	// Nor can a guess of the hidden contact be checked against what is public.
	other := c.m.theBrand().Brand
	other.SupportEmail = "desk@acme.example"
	if a, b := c.m.theBrand().rev, newBrandState(other).rev; a == "" || a != b {
		t.Errorf("rev tells the hidden contact apart: %q %q", a, b)
	}
	put(map[string]any{"support_email": "help@acme.example"}) // left out: stays
	if !c.m.theBrand().HideSupport {
		t.Error("the switch did not stay")
	}
	put(map[string]any{"signin_support": false}) // nothing to hide
	if !c.m.theBrand().isZero() {
		t.Errorf("not the standard look: %+v", c.m.theBrand().Brand)
	}

	for _, v := range []map[string]any{
		{"headline": strings.Repeat("é", maxHeadline+1)}, {"welcome": strings.Repeat("a", maxWelcome+1)},
		{"header": "red"}, {"highlight": "#12345g"}, {"header": "#000000;}body{"},
	} {
		if w := c.as(c.boss, "PUT", "/api/settings/brand", brandBody(v)); w.Code != 400 {
			t.Errorf("%v: %d", v, w.Code)
		}
	}

	// A header colour alone: buttons and the tab's icon stay the standard ones.
	put(map[string]any{"header": "#7A0000"})
	css := c.as(nil, "GET", "/brand.css", "").Body.String()
	if !strings.Contains(css, "--head:#7a0000;") || strings.Contains(css, "--primary:") || strings.Contains(css, "--mark:") {
		t.Errorf("header alone: %s", css)
	}
	page := c.as(nil, "GET", "/", "").Body.String()
	if !strings.Contains(page, `content="#7a0000"`) || !strings.Contains(page, `href="icon.svg"`) {
		t.Errorf("header alone: %s", page)
	}
	if w := c.as(nil, "GET", "/brand/icon.svg", ""); w.Code != 404 {
		t.Errorf("icon: %d", w.Code)
	}
	if s := c.m.weekly(time.Now()); s.Button != stdMailBlue {
		t.Errorf("mail button: %q", s.Button)
	}
	// A highlight alone leaves the header as it is.
	put(map[string]any{"highlight": "#ffd60a"})
	css = c.as(nil, "GET", "/brand.css", "").Body.String()
	if strings.Contains(css, "--head:") || !strings.Contains(css, "--mark:#ffd60a;") {
		t.Errorf("highlight alone: %s", css)
	}
	if page := c.as(nil, "GET", "/", "").Body.String(); !strings.Contains(page, `content="`+stdHead+`"`) {
		t.Errorf("highlight alone: %s", page)
	}

	// The preview works out the same, without saving.
	for _, u := range []*User{nil, c.anna, c.tech} {
		if w := c.as(u, "GET", "/api/settings/brand/preview?header=%23000000", ""); w.Code != 401 && w.Code != 403 {
			t.Errorf("%v: preview %d", u, w.Code)
		}
	}
	if w := c.as(c.boss, "GET", "/api/settings/brand/preview?accent=&header=%23000000&highlight=%23ff0000", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"--mark":"#ff0000"`) {
		t.Errorf("preview: %d %s", w.Code, w.Body)
	}
	if w := c.as(c.boss, "GET", "/api/settings/brand/preview?highlight=nope", ""); w.Code != 400 {
		t.Errorf("preview: %d", w.Code)
	}
	if c.m.theBrand().Header != "" {
		t.Error("the preview saved")
	}

	// A brand.json without the new fields reads as it did.
	old, err := parseBrand([]byte(`{"name":"Acme","accent":"#b00020","support_phone":"+31 20 1234567"}`))
	if err != nil || old.Header != "" || old.Highlight != "" || old.HideSupport {
		t.Fatalf("old file: %+v %v", old, err)
	}
	if s := newBrandState(old); s.headline() != stdHeadline || s.light["--head"] != "#b00020" || s.light["--mark"] != "" || s.publicBrand()["support"] == nil {
		t.Errorf("old file: %v", s.light)
	}
}

func TestBrandWords(t *testing.T) {
	s := newBrandState(Brand{Name: "Acme"})
	for in, want := range map[string]string{
		"Open HassFleet":               "Open Acme",
		"the HassFleet Connector":      "the HassFleet Connector",
		"Allow opening from HassFleet": "Allow opening from HassFleet",
	} {
		if got := s.words(in); got != want {
			t.Errorf("words(%q) = %q", in, got)
		}
	}
	for in, want := range map[string]string{
		textOpened: "Home Assistant opened through Acme",
		"Backup copied to HassFleet: 1 Jan (2 MB)":       "Backup copied to Acme: 1 Jan (2 MB)",
		"Opening through HassFleet switched on":          "Opening through Acme switched on",
		"HassFleet's own backup downloaded":              "Acme's own backup downloaded",
		"Backup made in 2 min, with a copy in HassFleet": "Backup made in 2 min, with a copy in Acme",
		`Renamed from "HassFleet test"`:                  `Renamed from "HassFleet test"`,
		"HassFleet Connector connected":                  "HassFleet Connector connected",
	} {
		if got := s.line(in); got != want {
			t.Errorf("line(%q) = %q", in, got)
		}
	}
	if got := standardBrand.line(textOpened); got != textOpened {
		t.Errorf("standard: %q", got)
	}
}

func brandBody(v map[string]any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func TestBrandAPI(t *testing.T) {
	c := newCustomers(t)
	dir := c.m.cfg.DataDir
	file := filepath.Join(dir, fileBrand)
	before := c.data(t)

	// As it is with nothing set.
	page := c.as(nil, "GET", "/", "").Body.String()
	for _, want := range []string{"<title>HassFleet</title>", `href="icon.svg"`, `content="` + stdHead + `"`} {
		if !strings.Contains(page, want) {
			t.Errorf("standard page lacks %q", want)
		}
	}
	if w := c.as(nil, "GET", "/brand/logo.png", ""); w.Code != 404 {
		t.Errorf("no logo: %d", w.Code)
	}

	set := brandBody(map[string]any{"name": `Acme <IT> & "Co"`, "accent": "#b00020", "show_name": true, "logo": base64.StdEncoding.EncodeToString(testPicture(t, "jpeg", 180, 40)),
		"support_name": "Acme desk", "support_phone": "+31 20 1234567", "support_email": "help@acme.example"})
	for _, u := range []*User{nil, c.anna, c.tech} {
		if w := c.as(u, "PUT", "/api/settings/brand", set); w.Code != 401 && w.Code != 403 {
			t.Errorf("%v may set the branding: %d", u, w.Code)
		}
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("written by someone who may not")
	}
	if w := c.as(c.boss, "PUT", "/api/settings/brand", set); w.Code != 200 {
		t.Fatalf("set: %d %s", w.Code, w.Body)
	}
	if c.data(t) != before {
		t.Error("hassfleet.json changed")
	}
	if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("brand.json: %v %v", fi, err)
	}

	page = c.as(nil, "GET", "/", "").Body.String()
	if !strings.Contains(page, "<title>Acme &lt;IT&gt; &amp; &#34;Co&#34;</title>") || strings.Contains(page, "<IT>") || !strings.Contains(page, `href="brand/logo.png?v=`) {
		t.Errorf("page: %s", page)
	}
	logo := c.as(nil, "GET", "/brand/logo.png", "")
	if logo.Code != 200 || logo.Header().Get("Content-Type") != "image/png" || logo.Header().Get("Content-Security-Policy") != "default-src 'none'; sandbox" {
		t.Errorf("logo: %d %v", logo.Code, logo.Header())
	}
	if css := c.as(nil, "GET", "/brand.css", "").Body.String(); !strings.Contains(css, "--head:#b00020;") || !strings.Contains(css, ":root[data-theme=dark]{") {
		t.Errorf("css: %s", css)
	}
	// The sign-in page shows the support contact until the admin switches it off,
	// and only as part of the brand.
	if body := c.as(nil, "GET", "/api/state", "").Body.String(); !strings.Contains(body, "Acme desk") || strings.Contains(body, `},"support":`) || !strings.Contains(body, `"brand":`) {
		t.Errorf("signed out: %s", body)
	}
	if body := c.as(c.anna, "GET", "/api/state", "").Body.String(); !strings.Contains(body, "help@acme.example") {
		t.Errorf("customer: %s", body)
	}

	// Recorded once, as a security matter; saving the same again is not.
	count := func() (n int) {
		c.m.mu.Lock()
		defer c.m.mu.Unlock()
		for _, e := range c.m.events {
			if strings.HasPrefix(e.Text, "Branding ") {
				if e.Kind != kindSecurity || e.UserID != c.boss.ID {
					t.Errorf("event: %+v", e)
				}
				n++
			}
		}
		return n
	}
	if w := c.as(c.boss, "PUT", "/api/settings/brand", set); w.Code != 200 || count() != 1 {
		t.Errorf("again: %d, %d events", w.Code, count())
	}
	if w := c.as(c.boss, "PUT", "/api/settings/brand", `{"logo":"`+base64.StdEncoding.EncodeToString([]byte("<svg/>"))+`"}`); w.Code != 400 {
		t.Errorf("svg: %d", w.Code)
	}

	// It is there after a restart, and in the self-backup.
	if got := newBrandState(loadBrand(dir)); got.rev != c.m.theBrand().rev || got.Name == "" {
		t.Errorf("loaded: %+v", got.Brand.Name)
	}
	b, err := c.m.makeSelfBackup()
	if err != nil || len(b.Files[fileBrand]) == 0 {
		t.Fatalf("backup: %v", err)
	}
	fresh := newTestManager(t)
	if err := fresh.restore(b); err != nil {
		t.Fatal(err)
	}
	if fresh.theBrand().rev != c.m.theBrand().rev {
		t.Error("restore lost the branding")
	}
	// Branding that cannot be used does not stop a restore and is not written.
	b.Files[fileBrand] = []byte(`{"name":"X","logo":"PHN2Zy8+"}`)
	other := newTestManager(t)
	if err := other.restore(b); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(other.cfg.DataDir, fileBrand)); !os.IsNotExist(err) || other.brandName() != productName {
		t.Errorf("bad branding restored: %v", err)
	}

	// A damaged file leaves the standard look.
	if err := os.WriteFile(file, []byte("{nonsense"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !loadBrand(dir).isZero() {
		t.Error("damaged file used")
	}

	if w := c.as(c.boss, "DELETE", "/api/settings/brand", ""); w.Code != 200 || count() != 2 || c.m.brandName() != productName {
		t.Errorf("reset: %d, %d events", w.Code, count())
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Error("brand.json still there")
	}
}

// The name is what e-mails, alerts, the weekly summary and new sign-in methods
// say.
func TestBrandElsewhere(t *testing.T) {
	now := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	m := weeklyManager(t, now)
	logo, err := cleanLogo(testPicture(t, "png", 120, 40))
	if err != nil {
		t.Fatal(err)
	}
	m.brand.Store(newBrandState(Brand{Name: "Acme: IT", Accent: "#ffcc00", Logo: logo}))

	s := m.weekly(now)
	s.URL = "https://fleet.example.com"
	for _, out := range []string{s.text(), s.html()} {
		if strings.Contains(out, "HassFleet") || !strings.Contains(out, "Open Acme: IT") {
			t.Errorf("weekly: %s", out)
		}
	}
	if html := s.html(); !strings.Contains(html, `src="cid:brandlogo"`) || strings.Contains(html, "#0277a8") {
		t.Errorf("weekly html: %s", html)
	}
	body := mailBody("text", s.html(), logo)
	if !strings.Contains(body, "multipart/related") || !strings.Contains(body, "Content-ID: <brandlogo>") {
		t.Errorf("mail: %.300s", body)
	}

	title, text := composeNotify(m.theBrand(), []Event{{Instance: "Home", Text: textOpened}}, 0)
	if title != "Acme: IT · Home" || text != "Home Assistant opened through Acme: IT" {
		t.Errorf("alert: %q %q", title, text)
	}

	page := httptest.NewRecorder()
	m.openPage(page, 403, "Open it from HassFleet", "Go to the home in HassFleet.", "")
	if body := page.Body.String(); strings.Contains(body, "HassFleet") || !strings.Contains(body, "Open it from Acme: IT · Acme: IT</title>") {
		t.Errorf("instance page: %s", body)
	}
	req := httptest.NewRequest("POST", "https://fleet.example.com/api/passkeys/begin", nil)
	if wa, _, err := m.relyingParty(req); err != nil || wa.Config.RPDisplayName != "Acme: IT" {
		t.Errorf("passkeys: %v", err)
	}

	u, err := url.Parse(totpURI([]byte("secret"), "anna", m.brandName()))
	if err != nil || u.Path != "/Acme IT:anna" || u.Query().Get("issuer") != "Acme IT" || strings.Contains(u.RawQuery, "+") {
		t.Errorf("totp: %v %v", u, err)
	}
}
