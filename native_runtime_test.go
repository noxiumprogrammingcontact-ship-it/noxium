package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRuntimeSmoke(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("cc is not installed")
	}

	dir := t.TempDir()
	source := filepath.Join(dir, "runtime_smoke.c")
	binary := filepath.Join(dir, "runtime_smoke")
	program := `#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <math.h>
#include <string.h>
#include <stdarg.h>
#include <unistd.h>
` + nativeRuntimeC + `
int main(void) {
    NoxValue values = nox_list();
    nox_list_push(values, nox_int(42));
    nox_list_push(values, nox_text("ready"));
    NoxValue record = nox_struct();
    nox_map_set(record, "status", nox_text("online"));
    printf("%s %lld %s %s\n",
        nox_type_name(values),
        nox_list_get(values, 0).as.integer,
        nox_map_get(record, "status").as.text,
        nox_type_name(nox_float(3.14)));
    nox_release(values);
    nox_release(record);
    return 0;
}
`
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(cc, "-std=c11", "-O2", source, "-lm", "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("native runtime did not compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native runtime failed: %v\n%s", err, output)
	}
	if got := strings.TrimSpace(string(output)); got != "list 42 online float" {
		t.Fatalf("unexpected runtime result: %q", got)
	}
}
