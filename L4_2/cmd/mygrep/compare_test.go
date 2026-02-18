package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareWithSystemGrep(t *testing.T) {
	if _, err := exec.LookPath("grep"); err != nil {
		t.Skip("system grep not found")
	}

	root := projectRoot(t)
	binPath := filepath.Join(t.TempDir(), "mygrep")

	build := exec.Command("go", "build", "-o", binPath, "./cmd/mygrep")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build mygrep: %v\n%s", err, out)
	}

	input := "alpha\nbeta\nALPHA\ngamma\n"
	pattern := "alpha"

	grepCmd := exec.Command("grep", "-n", "-i", pattern)
	grepCmd.Stdin = strings.NewReader(input)
	grepOut, err := grepCmd.Output()
	if err != nil {
		t.Fatalf("system grep failed: %v", err)
	}

	myCmd := exec.Command(binPath, "--mode", "local", "-n", "-i", "-p", pattern)
	myCmd.Stdin = strings.NewReader(input)
	myOut, err := myCmd.Output()
	if err != nil {
		t.Fatalf("mygrep failed: %v", err)
	}

	if !bytes.Equal(grepOut, myOut) {
		t.Fatalf("output mismatch\nexpected:\n%s\nactual:\n%s", grepOut, myOut)
	}
}

func projectRoot(t *testing.T) string {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Dir(filepath.Dir(wd))
}
