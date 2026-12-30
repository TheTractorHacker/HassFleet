package manager

// A customer's data: an export of it, and erasing it when the customer is
// removed. What is theirs is what happened while a home was with them.

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// timesWith are the times in was with a customer. A zero from is from the
// start, a zero until is still so.
func (in Instance) timesWith(group string) []span {
	var out []span
	for _, f := range in.Former {
		if f.Group == group {
			s := span{until: f.Until}
			if f.From != nil {
				s.from = *f.From
			}
			out = append(out, s)
		}
	}
	if from, ok := in.ownSince(); ok && in.Group == group {
		out = append(out, span{from: from})
	}
	return out
}

// nameWith is what in is called for a customer: its name when it is theirs,
// else the one it had when it last left them, or none where that was not noted.
func (in Instance) nameWith(group string) string {
	if in.Group == group {
		return in.Name
	}
	for _, f := range slices.Backward(in.Former) {
		if f.Group == group {
			return f.Name
		}
	}
	return ""
}

// within tells whether all of start up to end is in one of spans.
func within(spans []span, start, end time.Time) bool {
	return slices.ContainsFunc(spans, func(s span) bool {
		return (s.from.IsZero() || !start.Before(s.from)) && (s.until.IsZero() || end.Before(s.until))
	})
}

// overlaps tells whether some of start up to end is in one of spans.
func overlaps(spans []span, start, end time.Time) bool {
	return slices.ContainsFunc(spans, func(s span) bool {
		return (s.from.IsZero() || !end.Before(s.from)) && (s.until.IsZero() || start.Before(s.until))
	})
}

// historyOf is what of s was measured in spans.
func historyOf(s series, spans []span) series {
	pick := func(list []bucket, length time.Duration) []bucket {
		out := []bucket{}
		for _, b := range list {
			start := time.Unix(b.T, 0)
			if within(spans, start, start.Add(length-time.Second)) {
				out = append(out, b)
			}
		}
		return out
	}
	return series{Hours: pick(s.Hours, time.Hour), Days: pick(s.Days, 24*time.Hour)}
}

func copiesWithin(list []Copy, spans []span) []Copy {
	return slices.DeleteFunc(list, func(c Copy) bool {
		return !within(spans, c.Date, c.Date) || !within(spans, c.CopiedAt, c.CopiedAt)
	})
}

// eraseCustomer drops what is kept of a customer that was removed with all of
// it: its homes, what was kept of its time of homes that are elsewhere by now,
// and its activity lines. The security log and backups of HassFleet itself
// that were downloaded before are not changed.
func (m *Manager) eraseCustomer(id string, gone []Instance, former, people []string) {
	homes := map[string]bool{}
	for _, in := range gone {
		homes[in.ID] = true
		m.forget(in.ID)
	}
	left := map[string][]span{}
	m.store.View(func(d *Data) {
		for _, x := range former {
			if in := d.instance(x); in != nil {
				left[x] = in.timesWith(id)
			}
		}
	})
	for instID, spans := range left {
		m.mu.Lock()
		var drop []Copy
		m.copies[instID] = slices.DeleteFunc(m.copies[instID], func(c Copy) bool {
			theirs := overlaps(spans, c.Date, c.Date) || overlaps(spans, c.CopiedAt, c.CopiedAt)
			if theirs {
				drop = append(drop, c)
			}
			return theirs
		})
		dir := m.copyDir(instID)
		m.mu.Unlock()
		for _, c := range drop {
			_ = os.Remove(filepath.Join(dir, c.ID+".tar"))
			_ = os.Remove(filepath.Join(dir, c.ID+".json"))
		}
		m.history.drop(instID, func(start, end time.Time) bool { return overlaps(spans, start, end) })
	}
	m.history.save()
	m.mu.Lock()
	m.events = slices.DeleteFunc(m.events, func(e Event) bool {
		// A line that is nobody's may quote what was theirs.
		_, was := left[e.InstID]
		return e.Customer == id || e.Customer == nobody && (was || homes[e.InstID]) || e.Customer == "" && (homes[e.InstID] || e.InstID == "" && slices.Contains(people, e.UserID))
	})
	m.mu.Unlock()
	m.saveEvents()
}

type exportPerson struct {
	Username  string     `json:"username"`
	Level     string     `json:"level"`
	Created   time.Time  `json:"created"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	TwoFactor bool       `json:"two_factor"`
	Passkeys  int        `json:"passkeys"`
	SSO       bool       `json:"single_sign_on"`
	Disabled  bool       `json:"disabled"`
}

type exportInvite struct {
	Level   string    `json:"level"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
}

type exportHome struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Mode    string    `json:"connection"`
	Created time.Time `json:"added"`
	// Theirs tells whether it is with the customer now.
	Theirs bool `json:"with_this_customer"`
}

type exportData struct {
	ExportedAt time.Time      `json:"exported_at"`
	Name       string         `json:"name"`
	Created    time.Time      `json:"created"`
	Settings   *groupSettings `json:"settings"`
	People     []exportPerson `json:"people"`
	Invites    []exportInvite `json:"invite_links"`
	Homes      []exportHome   `json:"homes"`
}

// apiExportGroup sends what HassFleet holds of one customer as a ZIP file.
// With copies=1 the backup copies are in it too.
func (m *Manager) apiExportGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out := exportData{ExportedAt: time.Now().UTC(), People: []exportPerson{}, Invites: []exportInvite{}, Homes: []exportHome{}}
	var homes []Instance
	people := map[string]string{} // ID of the customer's own accounts -> name
	found := false
	m.store.View(func(d *Data) {
		g := d.group(id)
		if g == nil {
			return
		}
		found = true
		out.Name, out.Created, out.Settings = g.Name, g.Created, settingsOf(g)
		for _, u := range d.Users {
			gid, lv := u.customerGrant()
			if gid != id && !(u.Role == roleCustomer && len(u.Access) == 0 && u.LeftCustomer == id) {
				continue
			}
			people[u.ID] = u.Username
			out.People = append(out.People, exportPerson{Username: u.Username, Level: levelName[lv], Created: u.Created, LastLogin: u.LastLogin,
				TwoFactor: u.TOTPSecret != "", Passkeys: len(u.Passkeys), SSO: u.SSOSubject != "", Disabled: u.disabled()})
		}
		for _, iv := range d.Invites {
			if iv.Role == roleCustomer && len(iv.Access) == 1 && iv.Access[0].Group == id {
				out.Invites = append(out.Invites, exportInvite{Level: iv.Access[0].Level, Created: iv.Created, Expires: iv.Expires})
			}
		}
		for _, in := range d.Instances {
			if len(in.timesWith(id)) == 0 && in.Group != id {
				continue
			}
			homes = append(homes, *in)
			out.Homes = append(out.Homes, exportHome{ID: in.ID, Name: in.nameWith(id), Mode: in.Mode, Created: in.Created, Theirs: in.Group == id})
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "unknown customer")
		return
	}
	// It holds their data, and copies hold passwords.
	if !m.confirmFor(w, r, "", "") {
		return
	}
	withCopies := r.URL.Query().Get("copies") == "1"
	what := "without backup copies"
	if withCopies {
		what = "with backup copies"
	}
	m.audit(r, "info", nil, fmt.Sprintf("Customer %q exported, %s", out.Name, what))

	history := map[string]series{}
	copies := map[string][]Copy{}
	for _, in := range homes {
		spans := in.timesWith(id)
		history[in.ID] = historyOf(m.history.get(in.ID), spans)
		list := copiesWithin(m.copiesOf(in.ID), spans)
		for i := range list {
			list[i].Name = noAddresses(list[i].Name)
		}
		copies[in.ID] = append([]Copy{}, list...)
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileSafe(out.Name)+`_`+out.ExportedAt.Format("2006-01-02")+`.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	wait := 10 * time.Minute
	if withCopies {
		wait = copyWait
	}
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(wait)); err != nil {
		log.Printf("export of a customer keeps the short time limit: %v", err)
	}
	z := zip.NewWriter(w)
	err := m.writeExport(z, id, out, history, copies, people, withCopies)
	if err == nil {
		err = z.Close()
	}
	if err != nil {
		// The headers are gone: the browser gets a file that does not open.
		log.Printf("export of a customer stopped: %v", err)
	}
}

func (m *Manager) writeExport(z *zip.Writer, id string, out exportData, history map[string]series, copies map[string][]Copy, people map[string]string, withCopies bool) error {
	add := func(name string, v any) error {
		f, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: out.ExportedAt})
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	if err := add("customer.json", out); err != nil {
		return err
	}
	if err := add("history.json", history); err != nil {
		return err
	}
	if err := add("backup-copies.json", copies); err != nil {
		return err
	}

	// The activity as the customer reads it: nothing about the IT team's own
	// doings, and no names or addresses of its people.
	f, err := z.CreateHeader(&zip.FileHeader{Name: "activity.csv", Method: zip.Deflate, Modified: out.ExportedAt})
	if err != nil {
		return err
	}
	m.mu.Lock()
	events := slices.Clone(m.events)
	m.mu.Unlock()
	brand := m.theBrand()
	table := csv.NewWriter(f)
	_ = table.Write([]string{"time (UTC)", "level", "home", "who", "what"})
	for _, e := range events {
		if e.Customer != id {
			continue
		}
		text, ok := customerText(e.Text)
		if !ok {
			continue
		}
		who := ""
		if e.User != "" {
			who = itTeam
			if name, own := people[e.UserID]; own {
				who = name
			}
		}
		_ = table.Write([]string{e.At.UTC().Format(time.DateTime), e.Level, csvText(e.Instance), csvText(who), csvText(brand.line(text))})
	}
	table.Flush()
	if err := table.Error(); err != nil {
		return err
	}
	if !withCopies {
		return nil
	}
	for instID, list := range copies {
		for _, c := range list {
			src, err := os.Open(filepath.Join(m.copyDir(instID), c.ID+".tar"))
			if err != nil {
				continue // removed meanwhile
			}
			// Backups are compressed already.
			dst, err := z.CreateHeader(&zip.FileHeader{Name: "backups/" + instID + "/" + c.Date.Format("2006-01-02_1504") + "_" + c.ID + ".tar", Method: zip.Store, Modified: c.CopiedAt})
			if err == nil {
				_, err = io.Copy(dst, src)
			}
			src.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}
