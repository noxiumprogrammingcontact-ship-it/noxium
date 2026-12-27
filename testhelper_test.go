package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

var (
	noxBinOnce sync.Once
	noxBinPath string
)

func noxBin() string {
	noxBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "noxium-testbin-")
		if err != nil { panic(err) }
		bin := filepath.Join(dir, "noxium")
		cmd := exec.Command("go", "build", "-o", bin, ".")
		out, err := cmd.CombinedOutput()
		if err != nil { panic(string(out)) }
		noxBinPath = bin
	})
	return noxBinPath
}
