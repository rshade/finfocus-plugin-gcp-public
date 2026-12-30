package pricing

import (
	"regexp"
	"slices"
	"strings"
)

const mibPerGiB = 1024

// Families of machine types, the middle part of a name.
const (
	highCPU  = "highcpu"
	highMem  = "highmem"
	standard = "standard"
	megaMem  = "megamem"
	ultraMem = "ultramem"
)

const e2Rate = "E2 Instance"

// machineType is the part of a Compute Engine machine type that sets its price.
type machineType struct {
	Name             string     `json:"name"`
	Zone             string     `json:"zone"`
	VCPUs            float64    `json:"guestCpus"`
	MemoryMiB        int        `json:"memoryMb"`
	Accelerators     []struct{} `json:"accelerators"`
	BundledLocalSSDs *struct{}  `json:"bundledLocalSsds"`

	regions map[string]bool
}

// indexMachines joins the entries of one machine type, which Google lists once
// per zone.
func indexMachines(items []machineType) map[string]machineType {
	machines := map[string]machineType{}
	for _, item := range items {
		machine, seen := machines[item.Name]
		if !seen {
			machine = item
			machine.regions = map[string]bool{}
			machines[item.Name] = machine
		}
		if cut := strings.LastIndex(item.Zone, "-"); cut > 0 {
			machine.regions[item.Zone[:cut]] = true
		}
	}
	return machines
}

// series says how Google prices a group of machine types.
type series struct {
	// rate is the name in Google's SKU descriptions.
	rate string
	// families are the checked middle parts of a name, such as standard in
	// n2-standard-4.
	families []string
	// metal is set when the bare-metal sizes, such as c3-standard-192-metal,
	// were checked too.
	metal bool
	// sharedVCPUs is the part of a vCPU that Google bills for a shared-core E2
	// type, which reports two vCPUs.
	sharedVCPUs float64
	// wholeInstance marks a type with one price instead of vCPU and memory rates.
	wholeInstance bool
}

func (s series) billedVCPUs(machine machineType) float64 {
	if s.sharedVCPUs > 0 {
		return s.sharedVCPUs
	}
	return machine.VCPUs
}

// checkedSeries maps a machine series, or one machine type that has its own
// price, to the wording of its SKUs. Google has no field that links the two, and
// a similar name can have another rate: H4D-Megamem-192 is not priced as H4D. So
// a family joins only after its prices were compared with
// https://cloud.google.com/products/compute/pricing. All of these were compared
// on 2026-12-29.
var checkedSeries = map[string]series{
	"c2":  {rate: "Compute optimized", families: []string{standard}},
	"c2d": {rate: "C2D AMD Instance", families: []string{highCPU, highMem, standard}},
	"c3":  {rate: "C3 Instance", families: []string{highCPU, highMem, standard}, metal: true},
	"c3d": {rate: "C3D Instance", families: []string{highCPU, highMem, standard}},
	"c4":  {rate: "C4 Instance", families: []string{highCPU, highMem, standard}, metal: true},
	"c4a": {rate: "C4A Arm Instance", families: []string{highCPU, highMem, standard}, metal: true},
	"c4d": {rate: "C4D Instance", families: []string{highCPU, highMem, standard}, metal: true},
	"e2":  {rate: e2Rate, families: []string{highCPU, highMem, standard}},
	"h3":  {rate: "H3 Instance", families: []string{standard}},
	"h4d": {rate: "H4D Instance", families: []string{highMem, standard}},
	"m1":  {rate: "Memory-optimized Instance", families: []string{megaMem, ultraMem}},
	"m3":  {rate: "M3 Memory-optimized Instance", families: []string{megaMem, ultraMem}},
	"m4":  {rate: "M4 Instance", families: []string{megaMem, ultraMem}},
	"n1":  {rate: "N1 Predefined Instance", families: []string{highCPU, highMem, standard}},
	"n2":  {rate: "N2 Instance", families: []string{highCPU, highMem, standard}},
	"n2d": {rate: "N2D AMD Instance", families: []string{highCPU, highMem, standard}},
	"n4":  {rate: "N4 Instance", families: []string{highCPU, highMem, standard}},
	"n4a": {rate: "N4A Instance", families: []string{highCPU, highMem, standard}},
	"n4d": {rate: "N4D Instance", families: []string{highCPU, highMem, standard}},
	"t2a": {rate: "T2A Arm Instance", families: []string{standard}},
	"t2d": {rate: "T2D AMD Instance", families: []string{standard}},

	"e2-micro":        {rate: e2Rate, sharedVCPUs: 0.25},
	"e2-small":        {rate: e2Rate, sharedVCPUs: 0.5},
	"e2-medium":       {rate: e2Rate, sharedVCPUs: 1},
	"f1-micro":        {rate: "Micro Instance with burstable CPU", wholeInstance: true},
	"g1-small":        {rate: "Small Instance with 1 VCPU", wholeInstance: true},
	"m4-ultramem-224": {rate: "M4Ultramem224 Instance"},
}

// sizedName splits a name such as c3-standard-192-metal.
var sizedName = regexp.MustCompile(`^([a-z0-9]+)-([a-z]+)-[0-9]+(-metal)?$`)

func checkedSeriesOf(name string) (series, bool) {
	if exact, ok := checkedSeries[name]; ok && len(exact.families) == 0 {
		return exact, true
	}
	parts := sizedName.FindStringSubmatch(name)
	if parts == nil {
		return series{}, false
	}
	found := checkedSeries[parts[1]]
	if !slices.Contains(found.families, parts[2]) || (parts[3] != "" && !found.metal) {
		return series{}, false
	}
	return found, true
}
