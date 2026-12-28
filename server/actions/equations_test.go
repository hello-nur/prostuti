package actions

import "testing"

func TestBalanced(t *testing.T) {
	for equation, want := range map[string]bool{
		"2H2 + O2 -> 2H2O":                               true,
		"H2 + O2 -> H2O":                                 false,
		"CuSO4 + 4NH3 -> [Cu(NH3)4]SO4":                  true,
		"CuSO4 + 2NaOH → Cu(OH)2↓ + Na2SO4":              true,
		"CuSO4 + NaOH -> Cu(OH)2 + Na2SO4":               false,
		"3FeSO4 + 3AgNO3 -> 3Ag↓ + Fe2(SO4)3 + Fe(NO3)3": true,
		"2H2 + O2":           false,
		"H2 + (O2 -> H2O":    false,
		"water -> water":     false,
		"H2 + Cl2 -> 2HCl +": false,
	} {
		if got := Balanced(equation); got != want {
			t.Errorf("Balanced(%q) = %v", equation, got)
		}
	}
}
