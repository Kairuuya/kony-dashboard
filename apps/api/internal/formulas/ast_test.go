package formulas

import (
	"math"
	"testing"
)

func TestParseAndValidate_ValidPackingFormula(t *testing.T) {
	expr := `IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp)), @quantity * @packing_ct * @packing_mp / 3600, 0))`
	node, err := ParseAndValidate(expr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, err := node.Eval(map[string]Value{
		"machine_type": StrVal("PACKING"),
		"quantity":     NumVal(120),
		"packing_ct":   NumVal(101),
		"packing_mp":   NumVal(2),
	})
	if err != nil {
		t.Fatalf("eval error: %v", err)
	}
	expected := 120.0 * 101.0 * 2.0 / 3600.0
	if math.Abs(val.Num-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, val.Num)
	}
}

func TestParseAndValidate_Errors(t *testing.T) {
	if _, err := ParseAndValidate(""); err == nil {
		t.Fatal("expected error for empty formula")
	}
	if _, err := ParseAndValidate("@unknown_var * 2"); err == nil {
		t.Fatal("expected error for unknown variable")
	}
	if _, err := ParseAndValidate("EVAL(@quantity)"); err == nil {
		t.Fatal("expected error for unknown function")
	}
}
