package manager

// The MSP's own name, logo, colours, words on the sign-in page and support
// contact, for the whole install. They are kept in brand.json beside hassfleet.json and not in it: an
// older HassFleet rewrites hassfleet.json without what it does not know, and
// leaves other files alone. With nothing set, everything looks as HassFleet.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	productName = "HassFleet"

	fileBrand = "brand.json"

	maxBrandName   = 40
	maxSupportName = 60
	maxSupport     = 100       // phone and e-mail address
	maxHeadline    = 60        // on the sign-in page
	maxWelcome     = 160       // the line under it
	maxBrandFile   = 1 << 20   // brand.json
	maxLogoUpload  = 512 << 10 // the file that is chosen
	maxLogoStored  = 300 << 10 // what is kept of it
	minLogoSide    = 32
	maxLogoSide    = 1024

	stdHeadline = "Your homes, looked after."
	stdWelcome  = "See that everything is running, and ask us when it is not."

	// Colours of the standard look, as in app.css.
	stdHead        = "#14567a" // the header
	stdHeadDark    = "#101e24"
	stdAccentDark  = "#03a9f4" // the mark in the dark header
	stdPrimary     = "#0270ad" // buttons and links
	stdPrimaryDark = "#4fc3f7"

	stdMailBlue = "#0277a8" // the button of the weekly mail
)

// Brand is what brand.json holds. A zero value is the standard look.
type Brand struct {
	Name         string `json:"name,omitempty"`
	Accent       string `json:"accent,omitempty"`    // "#rrggbb"
	Logo         []byte `json:"logo,omitempty"`      // PNG, written by HassFleet
	HideName     bool   `json:"hide_name,omitempty"` // the logo already says the name
	SupportName  string `json:"support_name,omitempty"`
	SupportPhone string `json:"support_phone,omitempty"`
	SupportEmail string `json:"support_email,omitempty"`
	Header       string `json:"header,omitempty"`       // "#rrggbb", the header and the sign-in panel
	Highlight    string `json:"highlight,omitempty"`    // "#rrggbb", badges, initials and selected marks
	Headline     string `json:"headline,omitempty"`     // on the sign-in page; "" is stdHeadline
	Welcome      string `json:"welcome,omitempty"`      // under it; "" is stdWelcome
	HideSupport  bool   `json:"hide_support,omitempty"` // no support contact on the sign-in page
}

func (b Brand) isZero() bool { return reflect.DeepEqual(b, Brand{}) }

// support is the support contact, or nil.
func (b Brand) support() map[string]string {
	if b.SupportName == "" && b.SupportPhone == "" && b.SupportEmail == "" {
		return nil
	}
	return map[string]string{"name": b.SupportName, "phone": b.SupportPhone, "email": b.SupportEmail}
}

// brandState is the brand in use, with what follows from it.
type brandState struct {
	Brand
	shown       []byte // the logo as it is served: without its empty margins
	logoHash    string
	rev         string // changes with every change; "" for the standard look
	light, dark palette
}

func newBrandState(b Brand) *brandState {
	s := &brandState{Brand: b}
	if b.isZero() {
		return s
	}
	// Anyone can read rev, so a contact that is hidden from signed-out visitors
	// is not in it: a guess of it could be checked against the hash.
	open := b
	if b.HideSupport {
		open.SupportName, open.SupportPhone, open.SupportEmail = "", "", ""
	}
	raw, _ := json.Marshal(open)
	s.rev = shortHash(raw)
	if len(b.Logo) > 0 {
		s.shown = trimLogo(b.Logo)
		s.logoHash = shortHash(s.shown)
	}
	s.light, s.dark = brandPalettes(b.colours())
	return s
}

func shortHash(raw []byte) string {
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:8])
}

var standardBrand = &brandState{}

func (m *Manager) theBrand() *brandState {
	if s := m.brand.Load(); s != nil {
		return s
	}
	return standardBrand
}

func (s *brandState) name() string {
	if s.Name != "" {
		return s.Name
	}
	return productName
}

func (m *Manager) brandName() string { return m.theBrand().name() }

func (s *brandState) logoURL() string {
	if s.logoHash == "" {
		return ""
	}
	return "brand/logo.png?v=" + s.logoHash
}

// iconURL is the icon of the browser's tab.
func (s *brandState) iconURL() (url, kind string) {
	switch {
	case s.logoHash != "":
		return s.logoURL(), "image/png"
	case s.Accent != "":
		return "brand/icon.svg?v=" + s.rev, "image/svg+xml"
	}
	return "icon.svg", "image/svg+xml"
}

func (s *brandState) headline() string {
	if s.Headline != "" {
		return s.Headline
	}
	return stdHeadline
}

func (s *brandState) welcome() string {
	if s.Welcome != "" {
		return s.Welcome
	}
	return stdWelcome
}

// words puts the install's name into a text of HassFleet's own that says
// "HassFleet". The HassFleet Connector keeps its name: that is what it is
// called in Home Assistant.
func (s *brandState) words(text string) string {
	if s.Name == "" {
		return text
	}
	var b strings.Builder
	for {
		i := strings.Index(text, productName)
		if i < 0 {
			b.WriteString(text)
			return b.String()
		}
		rest := text[i+len(productName):]
		b.WriteString(text[:i])
		if strings.HasPrefix(rest, " Connector") || strings.HasSuffix(text[:i], "Allow opening from ") {
			b.WriteString(productName)
		} else {
			b.WriteString(s.Name)
		}
		text = rest
	}
}

// line is how a line of the activity log reads now. What is stored keeps its
// words, which other code matches; only the lines that are known to name the
// product are changed, so that names in other lines stay as they are.
func (s *brandState) line(text string) string {
	if s.Name == "" {
		return text
	}
	for _, p := range []string{"Backup copy failed", "Backup copy damaged", "Backup not made"} {
		if strings.HasPrefix(text, p) {
			return s.words(text)
		}
	}
	for _, p := range []string{"Home Assistant opened through ", "Backup copied to ", "Opening through ",
		"Home Assistant closed for everyone who had it open through ", ""} {
		if rest, ok := strings.CutPrefix(text, p+productName); ok && !strings.HasPrefix(rest, " Connector") {
			text = p + s.Name + rest
			break
		}
	}
	if rest, ok := strings.CutSuffix(text, ", with a copy in "+productName); ok {
		text = rest + ", with a copy in " + s.Name
	}
	return text
}

// ---- what may be set ------------------------------------------------------------

// brandText is a name as typed, on one line and without characters that turn
// the reading direction around or are not seen.
func brandText(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case r == '\u200c' || r == '\u200d': // joiners, which some scripts need
			return r
		case unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, plain(s))), " ")
}

var (
	colourPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	phonePattern  = regexp.MustCompile(`^[0-9+()./ -]{3,40}$`)
)

const badColour = "write the colour as # and six letters or digits, for example #1a73e8"

// cleanBrand checks every part of a brand, also one that was read from a file.
func cleanBrand(b Brand) (Brand, error) {
	b.Name = brandText(b.Name)
	if utf8.RuneCountInString(b.Name) > maxBrandName {
		return Brand{}, fmt.Errorf("the name can be at most %d characters", maxBrandName)
	}
	if b.Name == productName {
		b.Name = ""
	}
	for _, c := range []*string{&b.Accent, &b.Header, &b.Highlight} {
		if *c = strings.ToLower(strings.TrimSpace(*c)); *c != "" && !colourPattern.MatchString(*c) {
			return Brand{}, errors.New(badColour)
		}
	}
	if b.Headline = brandText(b.Headline); utf8.RuneCountInString(b.Headline) > maxHeadline {
		return Brand{}, fmt.Errorf("the headline can be at most %d characters", maxHeadline)
	}
	if b.Headline == stdHeadline {
		b.Headline = ""
	}
	if b.Welcome = brandText(b.Welcome); utf8.RuneCountInString(b.Welcome) > maxWelcome {
		return Brand{}, fmt.Errorf("the welcome line can be at most %d characters", maxWelcome)
	}
	if b.Welcome == stdWelcome {
		b.Welcome = ""
	}
	if len(b.Logo) > 0 {
		logo, err := cleanLogo(b.Logo)
		if err != nil {
			return Brand{}, err
		}
		b.Logo = logo
	} else {
		b.Logo, b.HideName = nil, false
	}
	b.SupportName = brandText(b.SupportName)
	if utf8.RuneCountInString(b.SupportName) > maxSupportName {
		return Brand{}, fmt.Errorf("the support name can be at most %d characters", maxSupportName)
	}
	b.SupportPhone = strings.TrimSpace(b.SupportPhone)
	if b.SupportPhone != "" && (!phonePattern.MatchString(b.SupportPhone) || !strings.ContainsAny(b.SupportPhone, "0123456789")) {
		return Brand{}, errors.New("the support phone number can hold digits, spaces and + ( ) - . /")
	}
	b.SupportEmail = strings.TrimSpace(b.SupportEmail)
	if b.SupportEmail != "" {
		a, err := mail.ParseAddress(b.SupportEmail)
		if err != nil || a.Address != b.SupportEmail || len(b.SupportEmail) > maxSupport || strings.ContainsFunc(b.SupportEmail, unicode.IsSpace) {
			return Brand{}, errors.New("the support e-mail address is not an e-mail address")
		}
	}
	if b.support() == nil {
		b.HideSupport = false // there is nothing to hide
	}
	return b, nil
}

// cleanLogo takes a PNG or JPEG, told by its content, and writes it anew as a
// PNG, so that nothing but the picture is kept. The size is read before the
// picture is unpacked.
func cleanLogo(raw []byte) ([]byte, error) {
	if len(raw) > maxLogoUpload {
		return nil, fmt.Errorf("the logo file can be at most %d KB", maxLogoUpload>>10)
	}
	var config func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	switch {
	case bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")):
		config, decode = png.DecodeConfig, png.Decode
	case bytes.HasPrefix(raw, []byte("\xff\xd8\xff")):
		config, decode = jpeg.DecodeConfig, jpeg.Decode
	default:
		return nil, errors.New("the logo must be a PNG or JPEG picture")
	}
	damaged := errors.New("this picture could not be read")
	c, err := config(bytes.NewReader(raw))
	if err != nil {
		return nil, damaged
	}
	if c.Width < minLogoSide || c.Height < minLogoSide || c.Width > maxLogoSide || c.Height > maxLogoSide {
		return nil, fmt.Errorf("the logo must be between %d and %d pixels wide and high; this one is %d by %d", minLogoSide, maxLogoSide, c.Width, c.Height)
	}
	src, err := decode(bytes.NewReader(raw))
	if err != nil {
		return nil, damaged
	}
	pic := image.NewNRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(pic, pic.Bounds(), src, src.Bounds().Min, draw.Src)
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, pic); err != nil {
		return nil, damaged
	}
	if out.Len() > maxLogoStored {
		return nil, errors.New("this logo has too much detail; use a smaller or simpler picture")
	}
	return out.Bytes(), nil
}

// trimLogo is the picture without its fully transparent margins, so that a logo
// with room around it is not shown small. Only what is served is trimmed:
// brand.json keeps the picture as it was uploaded, so that nothing has to be
// uploaded or written again, and an older HassFleet, which refuses a logo under
// minLogoSide, still takes the file.
func trimLogo(raw []byte) []byte {
	pic, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw
	}
	part, ok := pic.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return raw
	}
	all := pic.Bounds()
	var used image.Rectangle
	for y := all.Min.Y; y < all.Max.Y; y++ {
		for x := all.Min.X; x < all.Max.X; x++ {
			if _, _, _, a := pic.At(x, y).RGBA(); a != 0 {
				used = used.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if used.Empty() || used == all {
		return raw
	}
	var out bytes.Buffer
	if err := png.Encode(&out, part.SubImage(used)); err != nil {
		return raw
	}
	return out.Bytes()
}

// parseBrand reads the content of a brand.json.
func parseBrand(raw []byte) (Brand, error) {
	var b Brand
	if len(raw) > maxBrandFile {
		return Brand{}, errors.New("the file is too big")
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return Brand{}, err
	}
	return cleanBrand(b)
}

// loadBrand reads brand.json. One that cannot be used leaves the standard look:
// it is never a reason not to start.
func loadBrand(dir string) Brand {
	f, err := os.Open(filepath.Join(dir, fileBrand))
	if errors.Is(err, fs.ErrNotExist) {
		return Brand{}
	}
	var b Brand
	if err == nil {
		var raw []byte
		raw, err = io.ReadAll(io.LimitReader(f, maxBrandFile+1))
		f.Close()
		if err == nil {
			b, err = parseBrand(raw)
		}
	}
	if err != nil {
		log.Printf("the branding is not used: %s: %v", fileBrand, err)
		return Brand{}
	}
	return b
}

// writeBrand puts b in brand.json; the standard look has no file.
func writeBrand(dir string, b Brand) error {
	path := filepath.Join(dir, fileBrand)
	if b.isZero() {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return writeFile(path, raw)
}

// ---- colours ----------------------------------------------------------------------

type colour struct{ r, g, b float64 } // 0 to 255, whole numbers

var (
	white = colour{255, 255, 255}
	black = colour{}
)

func parseColour(s string) (colour, bool) {
	if !colourPattern.MatchString(s) {
		return colour{}, false
	}
	n, err := strconv.ParseUint(s[1:], 16, 32)
	return colour{float64(n >> 16), float64(n >> 8 & 255), float64(n & 255)}, err == nil
}

func (c colour) hex() string {
	return fmt.Sprintf("#%02x%02x%02x", int(c.r), int(c.g), int(c.b))
}

// mix is a moved the share t of the way to b.
func mix(a, b colour, t float64) colour {
	f := func(x, y float64) float64 { return math.Round(x + (y-x)*t) }
	return colour{f(a.r, b.r), f(a.g, b.g), f(a.b, b.b)}
}

// luminance and contrast as WCAG 2 has them.
func (c colour) luminance() float64 {
	f := func(v float64) float64 {
		if v /= 255; v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.r) + 0.7152*f(c.g) + 0.0722*f(c.b)
}

func contrast(a, b colour) float64 {
	x, y := a.luminance(), b.luminance()
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// textOn is black or white, whichever reads better. One of them always reaches
// 4.5 to 1.
func textOn(bg colour) colour {
	if contrast(white, bg) >= contrast(black, bg) {
		return white
	}
	return black
}

// moved is c, taken towards end only as far as ok needs.
func moved(c, end colour, ok func(colour) bool) colour {
	for i := 0; i <= 100; i++ {
		if x := mix(c, end, float64(i)/100); ok(x) {
			return x
		}
	}
	return end
}

// reads tells whether text in c reads on every one of the backgrounds.
func reads(c colour, min float64, backgrounds ...colour) bool {
	for _, bg := range backgrounds {
		if contrast(c, bg) < min {
			return false
		}
	}
	return true
}

// palette is the variables of app.css that follow the colours of the brand.
type palette map[string]string

// The surfaces of app.css that accented text is on.
var (
	lightCard = white
	lightPage = colour{0xf2, 0xf3, 0xf4}
	darkCard  = colour{0x1c, 0x1c, 0x1c}
	darkPage  = colour{0x11, 0x11, 0x11}
	darkFill  = colour{0x28, 0x28, 0x28}
)

// brandColours are the colours that were chosen. nil is not chosen: the header
// and the highlight then follow the main colour, and that one is the standard.
type brandColours struct {
	main      *colour // buttons and links
	head      *colour // the header and the sign-in panel
	highlight *colour // badges, initials and selected marks
}

func (b Brand) colours() brandColours {
	chosen := func(s string) *colour {
		if c, ok := parseColour(s); ok {
			return &c
		}
		return nil
	}
	return brandColours{chosen(b.Accent), chosen(b.Header), chosen(b.Highlight)}
}

// brandPalettes is what differs from app.css in light and in dark, or nil for
// the standard colours. Both set the same variables.
func brandPalettes(c brandColours) (light, dark palette) {
	if c == (brandColours{}) {
		return nil, nil
	}
	return lightPalette(c), darkPalette(c)
}

// seen is c, or a shade of it that stands out from the header it is on.
func seen(c, head colour) colour {
	return moved(c, textOn(head), func(x colour) bool { return contrast(x, head) >= 1.5 })
}

// lightInk is what is written on the white marks of the light header.
func lightInk(c brandColours) colour {
	if c.main != nil {
		return lightPrimary(*c.main)
	}
	// A shade of the header colour. A white or very light header has only grey
	// to give, which looks switched off: it takes the standard blue.
	if c.head != nil && contrast(*c.head, white) >= 1.35 {
		return moved(*c.head, black, func(x colour) bool { return reads(x, 4.5, white) })
	}
	ink, _ := parseColour(stdPrimary)
	return ink
}

// lightPrimary is the main colour for buttons and links in light mode, darker
// if it has to be to read on a card, on the page and on its own tint.
func lightPrimary(main colour) colour {
	return moved(main, black, func(x colour) bool {
		return reads(x, 4.5, lightCard, lightPage, mix(lightPage, main, 0.10))
	})
}

// headFill is the shade of the search field and of a hovered page in the
// header. On a white or black header the usual shade cannot be told apart from
// it, so it goes the other way.
func headFill(head, text colour) colour {
	fill, other := mix(head, white, 0.30), black
	if text == white {
		fill, other = mix(head, black, 0.18), white
	}
	if contrast(fill, head) < 1.1 {
		fill = mix(head, other, 0.08)
	}
	return fill
}

// onPage is the highlight colour, or the main one where a highlight would not
// be seen on the page, such as white in light mode.
func onPage(c, main colour, surfaces ...colour) colour {
	if reads(c, 1.2, surfaces...) {
		return c
	}
	return main
}

func lightPalette(c brandColours) palette {
	const tint = 0.10
	p := palette{}
	primary, _ := parseColour(stdPrimary)
	if c.main != nil {
		// Buttons and links.
		main := *c.main
		primary = lightPrimary(main)
		p["--primary"], p["--primary-hover"], p["--on-primary"] = primary.hex(), mix(primary, black, 0.2).hex(), textOn(primary).hex()
		p["--link"], p["--tint"] = primary.hex(), rgba(main, tint)
	}

	// The header is its colour itself, with black or white on it. ink is what
	// is written on the white marks in it.
	head, _ := parseColour(stdHead)
	ink := lightInk(c)
	switch {
	case c.head != nil:
		head = *c.head
	case c.main != nil:
		head = *c.main
	}
	if c.main != nil || c.head != nil {
		text := textOn(head)
		fill := headFill(head, text)
		hint := mix(text, fill, 0.15)
		if !reads(hint, 4.5, fill, head) {
			hint = text
		}
		// The mark is white, or in ink where white would not be seen.
		accent, onAccent := white, ink
		if contrast(head, white) < 1.35 {
			accent, onAccent = ink, textOn(ink)
		}
		p["--accent"], p["--on-accent"] = accent.hex(), onAccent.hex()
		p["--head"], p["--head-text"], p["--head-strong"], p["--head-fill"], p["--head-hint"] = head.hex(), text.hex(), text.hex(), fill.hex(), hint.hex()
	}

	// The selected page in the header, the counts in it and the initials.
	sel, selText, selBadge, badge := white, ink, ink, white
	if contrast(head, white) < 1.35 { // a white mark would not be seen
		sel, selText, selBadge, badge = ink, textOn(ink), white, ink
	}
	selBadgeText, badgeText := textOn(selBadge), ink
	if selBadge == white {
		selBadgeText = ink
	}
	if badge != white {
		badgeText = textOn(badge)
	}
	if c.highlight != nil {
		sel = seen(*c.highlight, head)
		selText = textOn(sel)
		selBadge, selBadgeText = selText, sel
		badge, badgeText = sel, selText
		marks(p, onPage(*c.highlight, primary, lightCard, lightPage), black, tint, lightCard, lightPage)
	}
	p["--head-sel"], p["--head-sel-text"], p["--head-sel-badge"], p["--head-sel-badge-text"] = sel.hex(), selText.hex(), selBadge.hex(), selBadgeText.hex()
	p["--badge"], p["--on-badge"] = badge.hex(), badgeText.hex()
	return p
}

func darkPalette(c brandColours) palette {
	const tint = 0.16
	p := palette{}
	primary, _ := parseColour(stdPrimaryDark)
	if c.main != nil {
		primary = moved(*c.main, white, func(x colour) bool {
			return reads(x, 4.5, darkCard, darkPage, darkFill, mix(darkFill, x, tint))
		})
		p["--primary"], p["--primary-hover"], p["--on-primary"] = primary.hex(), mix(primary, white, 0.3).hex(), textOn(primary).hex()
		p["--link"], p["--tint"] = primary.hex(), rgba(primary, tint)
	}

	head, _ := parseColour(stdHeadDark)
	accent, _ := parseColour(stdAccentDark)
	if c.main != nil || c.head != nil {
		// A dark header with a shade of the header's own colour, or the main one.
		// A header colour that is dark enough already is used as it is.
		base, ink := c.head, primary
		if base == nil {
			base = c.main
		} else if c.main == nil {
			ink = moved(*c.head, white, func(x colour) bool { return reads(x, 4.5, darkCard) })
		}
		if c.head != nil && reads(white, 10, *c.head) {
			head = *c.head
		} else {
			head = moved(mix(darkPage, *base, 0.18), black, func(x colour) bool { return reads(white, 10, x) })
		}
		accent = ink
		fill := mix(head, white, 0.09)
		hint := mix(ink, white, 0.5)
		if !reads(hint, 4.5, fill, head) {
			hint = white
		}
		p["--accent"], p["--on-accent"] = accent.hex(), textOn(accent).hex()
		p["--head"], p["--head-text"], p["--head-strong"], p["--head-fill"], p["--head-hint"] = head.hex(), "#f2f2f2", white.hex(), fill.hex(), hint.hex()
	}

	// The selected page is a white mark, with the light look's ink in it.
	selBadge := lightInk(c)
	sel, selText, badge := white, head, accent
	selBadgeText, badgeText := textOn(selBadge), textOn(badge)
	if c.highlight != nil {
		sel = seen(*c.highlight, head)
		selText = textOn(sel)
		selBadge, selBadgeText = selText, sel
		badge, badgeText = sel, selText
		marks(p, onPage(*c.highlight, primary, darkCard, darkPage, darkFill), white, tint, darkCard, darkPage, darkFill)
	}
	p["--head-sel"], p["--head-sel-text"], p["--head-sel-badge"], p["--head-sel-badge-text"] = sel.hex(), selText.hex(), selBadge.hex(), selBadgeText.hex()
	p["--badge"], p["--on-badge"] = badge.hex(), badgeText.hex()
	return p
}

// marks are the highlight colour on the page itself. --mark fills badges and
// initials, --mark-line is for ticks and borders, which need to be seen, and
// --mark-text for words. end is what a shade moves towards.
func marks(p palette, c, end colour, tint float64, surfaces ...colour) {
	line := moved(c, end, func(x colour) bool { return reads(x, 3, surfaces...) })
	text := moved(c, end, func(x colour) bool {
		for _, bg := range surfaces {
			if !reads(x, 4.5, bg, mix(bg, c, tint)) {
				return false
			}
		}
		return true
	})
	p["--mark"], p["--on-mark"] = c.hex(), textOn(c).hex()
	p["--mark-line"], p["--on-mark-line"] = line.hex(), textOn(line).hex()
	p["--mark-text"], p["--mark-tint"] = text.hex(), rgba(c, tint)
	// The soft fill behind initials and small tags.
	p["--soft"], p["--soft-text"] = rgba(c, 0.22), "var(--text)"
}

func rgba(c colour, a float64) string {
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", int(c.r), int(c.g), int(c.b), a)
}

// colourNotes says where the colour that is used is not the one chosen.
func colourNotes(c brandColours, light, dark palette) []string {
	notes := []string{}
	if c.main != nil {
		if light["--primary"] != c.main.hex() {
			notes = append(notes, "In light mode, buttons and links use "+light["--primary"]+", a darker shade, so that they stay readable.")
		}
		if dark["--primary"] != c.main.hex() {
			notes = append(notes, "In dark mode, buttons and links use "+dark["--primary"]+", a lighter shade, so that they stay readable.")
		}
	}
	if c.head != nil && dark["--head"] != c.head.hex() {
		notes = append(notes, "In dark mode, the header and the sign-in panel are a dark shade of the header colour.")
	}
	if c.highlight != nil && light["--head-sel"] != c.highlight.hex() {
		notes = append(notes, "The highlight colour is close to the header colour, so marks in the header use "+light["--head-sel"]+".")
	}
	if c.highlight != nil {
		for _, m := range []struct {
			mode string
			p    palette
		}{{"light", light}, {"dark", dark}} {
			if m.p["--mark"] != c.highlight.hex() {
				notes = append(notes, "The highlight colour would not be seen on the page in "+m.mode+" mode, so marks on the page use the main colour there.")
			}
		}
	}
	return notes
}

// paletteNames are the variables a palette can set, in the order they are
// written.
var paletteNames = []string{"--primary", "--primary-hover", "--on-primary", "--link", "--tint", "--accent", "--on-accent",
	"--head", "--head-text", "--head-strong", "--head-fill", "--head-hint", "--head-sel", "--head-sel-text", "--head-sel-badge", "--head-sel-badge-text",
	"--badge", "--on-badge", "--mark", "--on-mark", "--mark-line", "--on-mark-line", "--mark-text", "--mark-tint", "--soft", "--soft-text"}

// css is brand.css: the same three blocks as app.css, for the brand's colours.
func (s *brandState) css() string {
	if s.light == nil {
		return "/* The standard colours. */\n"
	}
	block := func(p palette) string {
		var b strings.Builder
		for _, k := range paletteNames {
			if v, ok := p[k]; ok {
				b.WriteString(k + ":" + v + ";")
			}
		}
		return b.String()
	}
	return ":root{" + block(s.light) + "}\n" +
		"@media (prefers-color-scheme:dark){:root:not([data-theme=light]){" + block(s.dark) + "}}\n" +
		":root[data-theme=dark]{" + block(s.dark) + "}\n"
}

// ---- serving ------------------------------------------------------------------------

func (m *Manager) serveBrandCSS(w http.ResponseWriter, r *http.Request) {
	s := m.theBrand()
	h := w.Header()
	h.Set("Content-Type", "text/css; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	// By what is in it: a newer HassFleet may work out other colours from the
	// same brand.
	css := s.css()
	h.Set("ETag", `"css`+shortHash([]byte(css))+`"`)
	http.ServeContent(w, r, "", time.Time{}, strings.NewReader(css))
}

// serveBrandLogo is open to all: the sign-in page shows it.
func (m *Manager) serveBrandLogo(w http.ResponseWriter, r *http.Request) {
	s := m.theBrand()
	if s.logoHash == "" {
		http.NotFound(w, r)
		return
	}
	servePicture(w, r, "image/png", s.logoHash, s.shown)
}

// serveBrandIcon is HassFleet's mark in the main colour, for the browser's tab
// when there is no logo.
func (m *Manager) serveBrandIcon(w http.ResponseWriter, r *http.Request) {
	s := m.theBrand()
	if s.Accent == "" {
		http.NotFound(w, r)
		return
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 34 34"><rect width="34" height="34" rx="10" fill="` + s.light["--primary"] +
		`"/><path d="M7 19l6-5 6 5v8H7z" fill="#ffffff"/><path d="M17 13.5l5-4.5 6 5v13h-7v-8.5z" fill="#ffffff"/></svg>`
	servePicture(w, r, "image/svg+xml", s.rev, []byte(svg))
}

func servePicture(w http.ResponseWriter, r *http.Request, kind, version string, raw []byte) {
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "no-cache")
	if r.URL.Query().Get("v") == version {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	h.Set("ETag", `"`+version+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
}

// ---- API ------------------------------------------------------------------------------

// publicBrand is what every page needs, signed in or not. All of it is shown to
// people who are not signed in, the support contact only if the admin wants.
func (s *brandState) publicBrand() map[string]any {
	icon, _ := s.iconURL()
	support := s.support()
	if s.HideSupport {
		support = nil
	}
	return map[string]any{"name": s.name(), "logo": s.logoURL(), "icon": icon, "show_name": s.logoHash == "" || !s.HideName, "rev": s.rev,
		"headline": s.headline(), "welcome": s.welcome(), "support": support}
}

type brandView struct {
	Name         string `json:"name"`
	Accent       string `json:"accent"`
	Logo         string `json:"logo"` // address of the stored one, or ""
	ShowName     bool   `json:"show_name"`
	SupportName  string `json:"support_name"`
	SupportPhone string `json:"support_phone"`
	SupportEmail string `json:"support_email"`

	Header        string `json:"header"`
	Highlight     string `json:"highlight"`
	Headline      string `json:"headline"` // "" is the standard one
	Welcome       string `json:"welcome"`
	SigninSupport bool   `json:"signin_support"`
	StdHeadline   string `json:"std_headline"`
	StdWelcome    string `json:"std_welcome"`
}

func (s *brandState) view() brandView {
	return brandView{Name: s.Name, Accent: s.Accent, Logo: s.logoURL(), ShowName: !s.HideName,
		SupportName: s.SupportName, SupportPhone: s.SupportPhone, SupportEmail: s.SupportEmail,
		Header: s.Header, Highlight: s.Highlight, Headline: s.Headline, Welcome: s.Welcome, SigninSupport: !s.HideSupport,
		StdHeadline: stdHeadline, StdWelcome: stdWelcome}
}

func (m *Manager) apiGetBrand(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, m.theBrand().view())
}

// apiBrandPreview works out what the colours lead to, without saving them.
func (m *Manager) apiBrandPreview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	b := Brand{Accent: strings.ToLower(q.Get("accent")), Header: strings.ToLower(q.Get("header")), Highlight: strings.ToLower(q.Get("highlight"))}
	for _, c := range []string{b.Accent, b.Header, b.Highlight} {
		if c != "" && !colourPattern.MatchString(c) {
			writeErr(w, http.StatusBadRequest, badColour)
			return
		}
	}
	out := map[string]any{"light": nil, "dark": nil, "notes": []string{}}
	if light, dark := brandPalettes(b.colours()); light != nil {
		out["light"], out["dark"], out["notes"] = light, dark, colourNotes(b.colours(), light, dark)
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) apiPutBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name         string `json:"name"`
		Accent       string `json:"accent"`
		Logo         []byte `json:"logo"` // base64; left out: the logo stays
		RemoveLogo   bool   `json:"remove_logo"`
		ShowName     *bool  `json:"show_name"`
		SupportName  string `json:"support_name"`
		SupportPhone string `json:"support_phone"`
		SupportEmail string `json:"support_email"`

		Header        string `json:"header"`
		Highlight     string `json:"highlight"`
		Headline      string `json:"headline"`
		Welcome       string `json:"welcome"`
		SigninSupport *bool  `json:"signin_support"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.brandMu.Lock()
	defer m.brandMu.Unlock()
	was := m.theBrand().Brand
	next := Brand{Name: req.Name, Accent: req.Accent, Logo: was.Logo, HideName: was.HideName,
		SupportName: req.SupportName, SupportPhone: req.SupportPhone, SupportEmail: req.SupportEmail,
		Header: req.Header, Highlight: req.Highlight, Headline: req.Headline, Welcome: req.Welcome, HideSupport: was.HideSupport}
	if req.SigninSupport != nil {
		next.HideSupport = !*req.SigninSupport
	}
	if req.ShowName != nil {
		next.HideName = !*req.ShowName
	}
	switch {
	case len(req.Logo) > 0:
		next.Logo = req.Logo
	case req.RemoveLogo:
		next.Logo = nil
	}
	next, err := cleanBrand(next)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !m.useBrand(w, r, was, next) {
		return
	}
	writeJSON(w, http.StatusOK, m.theBrand().view())
}

func (m *Manager) apiResetBrand(w http.ResponseWriter, r *http.Request) {
	m.brandMu.Lock()
	defer m.brandMu.Unlock()
	if !m.useBrand(w, r, m.theBrand().Brand, Brand{}) {
		return
	}
	writeJSON(w, http.StatusOK, m.theBrand().view())
}

// useBrand saves next and records what changed. Call with m.brandMu held.
func (m *Manager) useBrand(w http.ResponseWriter, r *http.Request, was, next Brand) bool {
	var changed []string
	if was.Name != next.Name {
		name := next.Name
		if name == "" {
			name = productName
		}
		changed = append(changed, "name "+strconv.Quote(name))
	}
	if !bytes.Equal(was.Logo, next.Logo) {
		if next.Logo == nil {
			changed = append(changed, "logo removed")
		} else {
			changed = append(changed, "new logo")
		}
	}
	if was.HideName != next.HideName && next.Logo != nil {
		changed = append(changed, "name beside the logo "+map[bool]string{true: "hidden", false: "shown"}[next.HideName])
	}
	for _, c := range []struct{ what, was, next, unset string }{
		{"colour ", was.Accent, next.Accent, "standard"},
		{"header colour ", was.Header, next.Header, "as the main colour"},
		{"highlight colour ", was.Highlight, next.Highlight, "as the main colour"},
	} {
		if c.was == c.next {
			continue
		}
		if c.next == "" {
			c.next = c.unset
		}
		changed = append(changed, c.what+c.next)
	}
	if was.Headline != next.Headline || was.Welcome != next.Welcome {
		changed = append(changed, "words on the sign-in page")
	}
	if was.HideSupport != next.HideSupport && next.support() != nil {
		changed = append(changed, "support contact on the sign-in page "+map[bool]string{true: "hidden", false: "shown"}[next.HideSupport])
	}
	if was.SupportName != next.SupportName || was.SupportPhone != next.SupportPhone || was.SupportEmail != next.SupportEmail {
		changed = append(changed, "support contact")
	}
	// A reset also removes a file that could not be read.
	if len(changed) == 0 && !next.isZero() {
		return true
	}
	if err := writeBrand(m.cfg.DataDir, next); err != nil {
		writeNotSaved(w, err)
		return false
	}
	m.brand.Store(newBrandState(next))
	switch {
	case len(changed) == 0:
	case next.isZero():
		m.audit(r, "info", nil, "Branding reset to the standard look")
	default:
		m.audit(r, "info", nil, "Branding changed: "+strings.Join(changed, ", "))
	}
	return true
}
