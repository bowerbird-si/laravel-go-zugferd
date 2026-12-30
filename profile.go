package zugferd

// Profile identifies a CII guideline, as in PHP ZugferdProfiles.
type Profile uint8

const (
	// Basic selects the Basic guideline.
	Basic Profile = 0
	// BasicWL selects the BasicWL guideline.
	BasicWL Profile = 1
	// EN16931 selects the EN16931 guideline.
	EN16931 Profile = 2
	// Extended selects the Extended guideline.
	Extended Profile = 3
	// XRechnung12 selects the XRechnung12 guideline.
	XRechnung12 Profile = 4
	// XRechnung20 selects the XRechnung20 guideline.
	XRechnung20 Profile = 5
	// XRechnung21 selects the XRechnung21 guideline.
	XRechnung21 Profile = 6
	// XRechnung22 selects the XRechnung22 guideline.
	XRechnung22 Profile = 7
	// Minimum selects the Minimum guideline.
	Minimum Profile = 8
	// XRechnung23 selects the XRechnung23 guideline.
	XRechnung23 Profile = 9
	// XRechnung30 selects the XRechnung30 guideline.
	XRechnung30 Profile = 10
)

var guidelines = [...]string{
	Basic:       "urn:cen.eu:en16931:2017#compliant#urn:factur-x.eu:1p0:basic",
	BasicWL:     "urn:factur-x.eu:1p0:basicwl",
	EN16931:     "urn:cen.eu:en16931:2017",
	Extended:    "urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended",
	XRechnung12: "urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_1.2",
	XRechnung20: "urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_2.0",
	XRechnung21: "urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_2.1",
	XRechnung22: "urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_2.2",
	Minimum:     "urn:factur-x.eu:1p0:minimum",
	XRechnung23: "urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_2.3",
	XRechnung30: "urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0",
}

// Guideline returns the canonical identifier, or an empty string for an invalid profile.
func (p Profile) Guideline() string {
	if int(p) >= len(guidelines) {
		return ""
	}
	return guidelines[p]
}

// ParseProfile recognizes both Factur-X and historical ZUGFeRD identifiers.
func ParseProfile(id string) (Profile, bool) {
	for i, guideline := range guidelines {
		if guideline == id {
			return Profile(i), true
		}
	}
	switch id {
	case "urn:cen.eu:en16931:2017#compliant#urn:zugferd.de:2p0:basic":
		return Basic, true
	case "urn:zugferd.de:2p0:basicwl":
		return BasicWL, true
	case "urn:cen.eu:en16931:2017#conformant#urn:zugferd.de:2p0:extended":
		return Extended, true
	case "urn:zugferd.de:2p0:minimum":
		return Minimum, true
	}
	return 0, false
}
