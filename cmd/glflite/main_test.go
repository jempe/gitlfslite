package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAskYesNo(t *testing.T) {
	tests := map[string]bool{
		"yes\n":    true,
		"y\n":      true,
		"  YES \n": true,
		"Y":        true,
		"no\n":     false,
		"n\n":      false,
		"\n":       false,
		"":         false,
		"maybe\n":  false,
	}

	for input, want := range tests {
		if got := askYesNo(bufio.NewReader(strings.NewReader(input)), "Continue?"); got != want {
			t.Errorf("askYesNo(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestAskYesNoSharedReader(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("no\nyes\n"))

	if askYesNo(reader, "First?") {
		t.Error("first answer should be no")
	}

	if !askYesNo(reader, "Second?") {
		t.Error("second answer should be yes")
	}
}

// TestCLITrackedFileDiscovery exercises the real command in a subprocess so
// that a CLI error cannot terminate the parent test process.
func TestCLITrackedFileDiscovery(t *testing.T) {
	if os.Getenv("GLFLITE_TEST_DISCOVERY") == "1" {
		os.Args = []string{"glflite", os.Getenv("GLFLITE_TEST_ACTION")}
		main()
		return
	}

	root := newTestRepo(t, "#GitLFSLite\n*.png\n*.mp4\n")
	writeTestFile(t, root, "images.png/photo.png", "hello")
	writeTestFile(t, root, "images.png/clip.mp4", "clip")
	writeTestFile(t, root, "images.png/readme.txt", "not tracked")
	writeTestFile(t, root, "ordinary.png", "ordinary")

	// A directory named like metadata must not be read as a sidecar.
	writeTestFile(t, root, "folder.glflite/notes.txt", "not metadata")

	for _, action := range []string{"update", "check"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCLITrackedFileDiscovery$")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GLFLITE_TEST_DISCOVERY=1", "GLFLITE_TEST_ACTION="+action)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", action, err, output)
		}
	}
	want := "./images.png/clip.mp4\n./images.png/photo.png\n./ordinary.png\n"
	for _, list := range []string{"rsync_list_glflite", "rsync_list_glflite_local"} {
		if got := readTestFile(t, filepath.Join(root, list)); got != want {
			t.Errorf("%s = %q, want %q", list, got, want)
		}
	}
	for _, file := range []string{"images.png/clip.mp4", "images.png/photo.png", "ordinary.png"} {
		if !fileExists(filepath.Join(root, getGLFLiteFilePath(file))) {
			t.Errorf("missing sidecar for %s", file)
		}
	}
	for _, file := range []string{"images.png", "images.png/readme.txt"} {
		if fileExists(filepath.Join(root, getGLFLiteFilePath(file))) {
			t.Errorf("unexpected sidecar for %s", file)
		}
	}
}
