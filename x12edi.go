package x12edi

import (
	"fmt"
	"strconv"
	"strings"
)

// Issue describes a structural validation error or warning in an X12 payload.
type Issue struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

// Segment represents a parsed ANSI X12 segment and its data elements.
type Segment struct {
	Index    int      `json:"index"`
	ID       string   `json:"id"`
	Elements []string `json:"elements"`
}

// ValidationResult summarizes envelope parsing and mandatory segment validation.
type ValidationResult struct {
	Valid          bool      `json:"valid"`
	TransactionSet string    `json:"transaction_set"`
	ElementSep     string    `json:"element_separator"`
	SegmentTerm    string    `json:"segment_terminator"`
	SegmentCount   int       `json:"segment_count"`
	Segments       []Segment `json:"segments"`
	ErrorCount     int       `json:"error_count"`
	WarningCount   int       `json:"warning_count"`
	Issues         []Issue   `json:"issues"`
}

var mandatorySegments = map[string][]string{
	"204": {"ISA", "GS", "ST", "B2", "B2A", "S5", "SE", "GE", "IEA"},
	"990": {"ISA", "GS", "ST", "B1", "SE", "GE", "IEA"},
	"214": {"ISA", "GS", "ST", "B10", "AT7", "SE", "GE", "IEA"},
	"210": {"ISA", "GS", "ST", "B3", "L3", "SE", "GE", "IEA"},
	"997": {"ISA", "GS", "ST", "AK1", "AK9", "SE", "GE", "IEA"},
	"322": {"ISA", "GS", "ST", "Q5", "N7", "SE", "GE", "IEA"},
}

// Sample204 returns a valid ANSI ASC X12 204 Motor Carrier Load Tender sample.
func Sample204() string {
	return "ISA*00*          *00*          *ZZ*SHIPPER01      *ZZ*CARRIER01      *261205*1200*U*00401*000000101*0*P*:~" +
		"GS*SM*SHIPPER01*CARRIER01*20261205*1200*101*X*004010~" +
		"ST*204*0001~" +
		"B2**SCAC**LOAD202601**PP~" +
		"B2A*00*LT~" +
		"L11*PO99881*PO~" +
		"S5*1*LD~" +
		"N1*SH*MIDWEST DISTRIBUTION~" +
		"S5*2*UL~" +
		"N1*CN*IOWA FREIGHT HUB~" +
		"L3*42000*G***245000~" +
		"SE*10*0001~" +
		"GE*1*101~" +
		"IEA*1*000000101~"
}

// Validate parses an ANSI ASC X12 freight payload and audits delimiters,
// ISA/IEA, GS/GE, ST/SE control numbers, SE01 segment counts, and mandatory
// transaction set segments.
func Validate(payload string) ValidationResult {
	raw := strings.TrimSpace(payload)
	res := ValidationResult{
		Valid:    false,
		Segments: []Segment{},
		Issues:   []Issue{},
	}

	if !strings.HasPrefix(raw, "ISA") || len(raw) < 4 {
		res.Issues = append(res.Issues, Issue{
			Severity: "error",
			Code:     "MISSING_ISA",
			Message:  "Payload must begin with an ISA interchange control header.",
		})
		res.ErrorCount = 1
		return res
	}

	elemSep := string(raw[3])
	segTerm := "~"
	if len(raw) >= 106 {
		segTerm = string(raw[105])
	} else if !strings.Contains(raw, "~") && strings.Contains(raw, "\n") {
		segTerm = "\n"
	}

	res.ElementSep = elemSep
	res.SegmentTerm = segTerm

	parts := strings.Split(raw, segTerm)
	seen := make(map[string]bool)
	var isa, iea, gs, ge, st, se *Segment

	for _, p := range parts {
		clean := strings.Trim(p, "\r\n ")
		if clean == "" {
			continue
		}
		elems := strings.Split(clean, elemSep)
		seg := Segment{
			Index:    len(res.Segments) + 1,
			ID:       elems[0],
			Elements: elems,
		}
		res.Segments = append(res.Segments, seg)
		seen[seg.ID] = true
		ptr := &res.Segments[len(res.Segments)-1]
		switch seg.ID {
		case "ISA":
			if isa == nil {
				isa = ptr
			}
		case "IEA":
			iea = ptr
		case "GS":
			if gs == nil {
				gs = ptr
			}
		case "GE":
			ge = ptr
		case "ST":
			if st == nil {
				st = ptr
			}
		case "SE":
			se = ptr
		}
	}
	res.SegmentCount = len(res.Segments)

	if st == nil || len(st.Elements) < 2 || strings.TrimSpace(st.Elements[1]) == "" {
		res.Issues = append(res.Issues, Issue{
			Severity: "error",
			Code:     "MISSING_ST",
			Message:  "Missing ST transaction set header or transaction code.",
		})
	} else {
		res.TransactionSet = strings.TrimSpace(st.Elements[1])
		if reqs, ok := mandatorySegments[res.TransactionSet]; ok {
			for _, req := range reqs {
				if !seen[req] {
					res.Issues = append(res.Issues, Issue{
						Severity: "error",
						Code:     "MISSING_" + req,
						Message:  fmt.Sprintf("Required segment %s is missing for X12 %s.", req, res.TransactionSet),
					})
				}
			}
		} else {
			res.Issues = append(res.Issues, Issue{
				Severity: "warning",
				Code:     "UNSUPPORTED_TX_SET",
				Message:  fmt.Sprintf("Transaction set %s validated for envelope only; built-in templates cover 204, 990, 214, 210, 997, 322.", res.TransactionSet),
			})
		}
	}

	if isa != nil && iea != nil && len(isa.Elements) > 13 && len(iea.Elements) > 2 {
		if strings.TrimSpace(isa.Elements[13]) != strings.TrimSpace(iea.Elements[2]) {
			res.Issues = append(res.Issues, Issue{
				Severity: "error",
				Code:     "ISA_IEA_CONTROL_MISMATCH",
				Message:  fmt.Sprintf("ISA13 (%s) does not match IEA02 (%s).", strings.TrimSpace(isa.Elements[13]), strings.TrimSpace(iea.Elements[2])),
			})
		}
	}
	if gs != nil && ge != nil && len(gs.Elements) > 6 && len(ge.Elements) > 2 {
		if strings.TrimSpace(gs.Elements[6]) != strings.TrimSpace(ge.Elements[2]) {
			res.Issues = append(res.Issues, Issue{
				Severity: "error",
				Code:     "GS_GE_CONTROL_MISMATCH",
				Message:  fmt.Sprintf("GS06 (%s) does not match GE02 (%s).", strings.TrimSpace(gs.Elements[6]), strings.TrimSpace(ge.Elements[2])),
			})
		}
	}
	if st != nil && se != nil {
		if len(st.Elements) > 2 && len(se.Elements) > 2 {
			if strings.TrimSpace(st.Elements[2]) != strings.TrimSpace(se.Elements[2]) {
				res.Issues = append(res.Issues, Issue{
					Severity: "error",
					Code:     "ST_SE_CONTROL_MISMATCH",
					Message:  fmt.Sprintf("ST02 (%s) does not match SE02 (%s).", strings.TrimSpace(st.Elements[2]), strings.TrimSpace(se.Elements[2])),
				})
			}
		}
		if len(se.Elements) > 1 {
			declared, err := strconv.Atoi(strings.TrimSpace(se.Elements[1]))
			actual := se.Index - st.Index + 1
			if err == nil && declared != actual {
				res.Issues = append(res.Issues, Issue{
					Severity: "error",
					Code:     "SE01_SEGMENT_COUNT_MISMATCH",
					Message:  fmt.Sprintf("SE01 declares %d segments between ST and SE, but actual count is %d.", declared, actual),
				})
			}
		}
	}

	for _, iss := range res.Issues {
		if iss.Severity == "error" {
			res.ErrorCount++
		} else {
			res.WarningCount++
		}
	}
	res.Valid = res.ErrorCount == 0
	return res
}
