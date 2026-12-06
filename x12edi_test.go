package x12edi_test

import (
	"fmt"
	"testing"

	"github.com/stjmelliott/x12edi-go"
)

func TestValidateSample204(t *testing.T) {
	res := x12edi.Validate(x12edi.Sample204())
	if !res.Valid {
		t.Fatalf("expected valid 204 sample, got issues: %+v", res.Issues)
	}
	if res.TransactionSet != "204" {
		t.Fatalf("expected transaction set 204, got %s", res.TransactionSet)
	}
	if res.SegmentCount != 14 {
		t.Fatalf("expected 14 segments, got %d", res.SegmentCount)
	}
}

func TestValidateMissingISA(t *testing.T) {
	res := x12edi.Validate("ST*204*0001~SE*2*0001~")
	if res.Valid || res.ErrorCount != 1 || res.Issues[0].Code != "MISSING_ISA" {
		t.Fatalf("expected MISSING_ISA error, got %+v", res)
	}
}

func TestValidateControlMismatchAndCount(t *testing.T) {
	bad := "ISA*00*          *00*          *ZZ*SHIPPER01      *ZZ*CARRIER01      *261205*1200*U*00401*000000101*0*P*:~" +
		"GS*SM*SHIPPER01*CARRIER01*20261205*1200*101*X*004010~" +
		"ST*204*0001~B2**SCAC**L1**PP~B2A*00*LT~S5*1*LD~SE*99*9999~GE*1*102~IEA*1*000000999~"
	res := x12edi.Validate(bad)
	if res.Valid {
		t.Fatalf("expected invalid result for mismatched controls")
	}
	if res.ErrorCount < 4 {
		t.Fatalf("expected at least 4 errors, got %d (%+v)", res.ErrorCount, res.Issues)
	}
}

func TestValidate214Status(t *testing.T) {
	p214 := "ISA*00*          *00*          *ZZ*CARRIER01      *ZZ*SHIPPER01      *261205*1400*U*00401*000000214*0*P*:~" +
		"GS*QM*CARRIER01*SHIPPER01*20261205*1400*214*X*004010~" +
		"ST*214*0001~B10*PRO12345*SHP99*SCAC~AT7*X1*NS***20261205*1400*CT~SE*4*0001~GE*1*214~IEA*1*000000214~"
	res := x12edi.Validate(p214)
	if !res.Valid || res.TransactionSet != "214" {
		t.Fatalf("expected valid 214, got %+v", res)
	}
}

func ExampleValidate() {
	res := x12edi.Validate(x12edi.Sample204())
	fmt.Printf("valid=%v tx=%s segments=%d\n", res.Valid, res.TransactionSet, res.SegmentCount)
	// Output:
	// valid=true tx=204 segments=14
}
