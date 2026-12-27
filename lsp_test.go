package main

import "testing"

func TestDiagnoseSource(t *testing.T) {
	if diagnostics := diagnoseSource("f\"main\" paras() {", "broken.nox"); len(diagnostics) == 0 ||
		diagnostics[0].Code != "N001" {
		t.Fatalf("expected structured syntax diagnostic: %#v", diagnostics)
	}
	if diagnostics := diagnoseSource("f\"main\" paras() { }\n", "valid.nox"); len(diagnostics) != 0 {
		t.Fatalf("valid source produced diagnostics: %#v", diagnostics)
	}
}
