//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Candidate

// Package inventory holds the host inventory a user is importing: the parsed
// file, each host's checks and the edits made in the table, until the
// import form adds the hosts to the fleet.
package inventory

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"github.com/goiridium/iridium-demo/iridium/telemetry"
)

// Candidate is one host in an inventory file.
type Candidate struct {
	ID         uint
	Name       string
	Role       string
	Rack       string
	Address    string
	FanProfile string // empty: the role's default
	PowerCap   int    // 0: the role's default
	Include    bool
	Status     string
	Note       string
}

// Candidate statuses.
const (
	Ready   = "ready"
	Check   = "check"
	Skipped = "skipped"
	Left    = "left"
)

// MaxLines bounds an inventory file.
const MaxLines = 64

// Draft is a user's inventory, waiting to be imported. Mu guards Lines; the
// table's slice driver takes it too.
type Draft struct {
	Mu       sync.RWMutex
	FileName string
	Lines    []Candidate
}

// Drafts live on the server, keyed by user, so the form, the table and its
// edit modals all read the same inventory.
var (
	mu     sync.Mutex
	drafts = map[uint]*Draft{}
)

// For returns the user's draft, creating an empty one.
func For(userID uint) *Draft {
	mu.Lock()
	defer mu.Unlock()
	d := drafts[userID]
	if d == nil {
		d = &Draft{}
		drafts[userID] = d
	}
	return d
}

// Lines copies the user's candidates and the file they came from.
func Lines(userID uint) (string, []Candidate) {
	d := For(userID)
	d.Mu.RLock()
	defer d.Mu.RUnlock()
	return d.FileName, append([]Candidate(nil), d.Lines...)
}

// Clear empties the user's draft.
func Clear(userID uint) {
	d := For(userID)
	d.Mu.Lock()
	d.FileName, d.Lines = "", nil
	d.Mu.Unlock()
}

// Store parses an inventory file into the user's draft.
func Store(userID uint, fileName string, data []byte) error {
	lines, err := parse(data)
	if err != nil {
		return err
	}
	d := For(userID)
	d.Mu.Lock()
	d.FileName, d.Lines = fileName, lines
	d.Mu.Unlock()
	Recheck(userID)
	return nil
}

// LoadSample fills the user's draft with the sample inventory, for the
// browser build, where file uploads don't work.
func LoadSample(userID uint) {
	_ = Store(userID, "sample-inventory.csv", []byte(SampleCSV))
}

// Recheck runs every candidate's checks again, in file order, against the
// fleet and the candidates above it. Call it after any edit.
func Recheck(userID uint) {
	taken := telemetry.Default.Taken()
	room := telemetry.Default.Room()
	d := For(userID)
	d.Mu.Lock()
	defer d.Mu.Unlock()
	for i := range d.Lines {
		c := &d.Lines[i]
		if !c.Include {
			c.Status, c.Note = Left, "Left out of this import"
			continue
		}
		spec := c.Spec(false, "")
		if problem := telemetry.Default.CheckSpec(spec, taken); problem != "" {
			c.Status, c.Note = Skipped, problem
			continue
		}
		taken[c.Name], taken[c.Address] = true, true
		if room == 0 {
			c.Status, c.Note = Skipped, fmt.Sprintf("The server room is full (%d hosts)", telemetry.MaxHosts)
			continue
		}
		room--
		var notes []string
		if c.FanProfile == "" {
			notes = append(notes, "No fan curve: uses the default fan curve above")
		}
		if c.PowerCap == 0 {
			notes = append(notes, "No power cap: uses the role's default")
		}
		c.Status, c.Note = Ready, strings.Join(notes, " · ")
		if len(notes) > 0 {
			c.Status = Check
		}
	}
}

// Counts summarises the user's candidates.
func Counts(lines []Candidate) (ready, check, skipped, left int) {
	for _, c := range lines {
		switch c.Status {
		case Ready:
			ready++
		case Check:
			check++
		case Skipped:
			skipped++
		default:
			left++
		}
	}
	return
}

// Spec is the host the fleet will add. A candidate with no fan curve takes
// the form's default, or its role's when that is empty too.
func (c Candidate) Spec(maintenance bool, fanProfile string) telemetry.HostSpec {
	profile := c.FanProfile
	if profile == "" {
		profile = fanProfile
	}
	return telemetry.HostSpec{
		Name:        c.Name,
		Role:        c.Role,
		Rack:        c.Rack,
		Address:     c.Address,
		FanProfile:  profile,
		PowerCap:    c.PowerCap,
		Maintenance: maintenance,
	}
}

// Specs are the hosts an import adds: the candidates that passed their checks.
func Specs(lines []Candidate, maintenance bool, fanProfile, notes string) []telemetry.HostSpec {
	var specs []telemetry.HostSpec
	for _, c := range lines {
		if c.Status == Ready || c.Status == Check {
			s := c.Spec(maintenance, fanProfile)
			s.Notes = notes
			specs = append(specs, s)
		}
	}
	return specs
}

var columns = []string{"name", "role", "rack", "address", "fan_profile", "power_cap"}

// parse reads an inventory CSV. Its columns may come in any order; fan_profile
// and power_cap are optional.
func parse(data []byte) ([]Candidate, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, errors.New("the file is empty or isn't a CSV")
	}
	index := map[string]int{}
	for i, h := range header {
		index[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, c := range columns[:4] {
		if _, ok := index[c]; !ok {
			return nil, fmt.Errorf("the header needs name, role, rack and address columns (missing %s)", c)
		}
	}
	var lines []Candidate
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", len(lines)+2, err)
		}
		if len(lines) == MaxLines {
			return nil, fmt.Errorf("an inventory can list at most %d hosts", MaxLines)
		}
		get := func(col string) string {
			if j, ok := index[col]; ok && j < len(rec) {
				return strings.TrimSpace(rec[j])
			}
			return ""
		}
		if get("name")+get("address") == "" {
			continue
		}
		c := Candidate{
			ID:         uint(len(lines) + 1),
			Name:       strings.ToLower(get("name")),
			Role:       strings.ToLower(get("role")),
			Rack:       rackName(get("rack")),
			Address:    get("address"),
			FanProfile: strings.ToLower(get("fan_profile")),
			Include:    true,
		}
		c.PowerCap, _ = strconv.Atoi(get("power_cap"))
		lines = append(lines, c)
	}
	if len(lines) == 0 {
		return nil, errors.New("the file has a header but no hosts")
	}
	return lines, nil
}

// rackName accepts "A1" as well as "Rack A1".
func rackName(v string) string {
	v = strings.TrimSpace(v)
	if v != "" && !strings.HasPrefix(strings.ToLower(v), "rack ") {
		v = "Rack " + v
	}
	if len(v) > 5 {
		v = "Rack " + strings.ToUpper(v[5:])
	}
	return v
}

// SampleCSV is the sample inventory. Most hosts are ready; a few need fixing in
// the table before they can be added.
const SampleCSV = `name,role,rack,address,fan_profile,power_cap
web-05,web,A1,10.20.1.40,balanced,260
web-06,web,A1,10.20.1.41,,
api-04,api,B1,10.20.3.42,balanced,280
db-04,db,A2,10.20.2.43,performance,400
cache-02,cache,A1,10.20.1.44,quiet,200
gpu-04,gpu,B1,10.20.3.45,performance,1250
web-01,web,A2,10.20.2.46,balanced,
stor-03,storage,A2,192.168.4.47,quiet,300
edge-01,edge,B1,10.20.3.48,,
`
