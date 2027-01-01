//go:build windows

package cdp

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestBrowserSupervisorKillsProcessTreeOnExit(t *testing.T) {
	if os.Getenv("MAESTRO_JOB_CHILD") == "1" {
		_, _ = fmt.Fprintf(os.Stdout, "ready %d\n", os.Getpid())
		time.Sleep(30 * time.Second)
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestBrowserSupervisorKillsProcessTreeOnExit$")
	cmd.Env = append(
		os.Environ(),
		browserSupervisorEnv+"=1",
		browserExecutableEnv+"="+os.Args[0],
		"MAESTRO_JOB_CHILD=1",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		t.Fatal("browser supervisor did not start child")
	}
	parts := strings.Fields(scanner.Text())
	if len(parts) != 2 || parts[0] != "ready" {
		t.Fatalf("unexpected child output %q", scanner.Text())
	}
	childPID, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	child, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(childPID))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(child)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	status, err := windows.WaitForSingleObject(child, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if status != windows.WAIT_OBJECT_0 {
		t.Fatal("child survived browser supervisor exit")
	}
}
