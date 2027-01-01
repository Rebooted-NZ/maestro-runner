//go:build windows

package cdp

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/go-rod/rod/lib/launcher"
	"golang.org/x/sys/windows"
)

const (
	browserSupervisorEnv = "MAESTRO_RUNNER_BROWSER_SUPERVISOR"
	browserExecutableEnv = "MAESTRO_RUNNER_BROWSER_EXECUTABLE"
)

func init() {
	if os.Getenv(browserSupervisorEnv) != "1" {
		return
	}
	os.Exit(runBrowserSupervisor())
}

func configureBrowserProcessJob(l *launcher.Launcher, browserBin string) error {
	if browserBin == "" {
		b := launcher.NewBrowser()
		b.RootDir = launcher.DefaultBrowserDir
		var err error
		browserBin, err = b.Get()
		if err != nil {
			return fmt.Errorf("resolve browser for process job: %w", err)
		}
	}
	supervisor, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve browser supervisor: %w", err)
	}
	l.Bin(supervisor).Env(append(
		os.Environ(),
		browserSupervisorEnv+"=1",
		browserExecutableEnv+"="+browserBin,
	)...)
	return nil
}

func runBrowserSupervisor() int {
	browserBin := os.Getenv(browserExecutableEnv)
	if browserBin == "" {
		_, _ = fmt.Fprintln(os.Stderr, "missing browser executable")
		return 1
	}

	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "create browser job: %v\n", err)
		return 1
	}
	defer windows.CloseHandle(job)
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "configure browser job: %v\n", err)
		return 1
	}

	commandLine := make([]string, 0, len(os.Args))
	commandLine = append(commandLine, browserBin)
	commandLine = append(commandLine, os.Args[1:]...)
	quoted := make([]string, len(commandLine))
	for i, arg := range commandLine {
		quoted[i] = syscall.EscapeArg(arg)
	}
	command, err := windows.UTF16PtrFromString(strings.Join(quoted, " "))
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	startup := windows.StartupInfo{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	process := windows.ProcessInformation{}
	childEnvironment := make([]uint16, 0)
	for _, value := range os.Environ() {
		if strings.HasPrefix(value, browserSupervisorEnv+"=") || strings.HasPrefix(value, browserExecutableEnv+"=") {
			continue
		}
		childEnvironment = append(childEnvironment, utf16.Encode([]rune(value))...)
		childEnvironment = append(childEnvironment, 0)
	}
	childEnvironment = append(childEnvironment, 0)
	if err := windows.CreateProcess(
		nil,
		command,
		nil,
		nil,
		true,
		windows.CREATE_SUSPENDED|windows.CREATE_UNICODE_ENVIRONMENT,
		&childEnvironment[0],
		nil,
		&startup,
		&process,
	); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "start browser: %v\n", err)
		return 1
	}
	defer windows.CloseHandle(process.Process)
	defer windows.CloseHandle(process.Thread)
	if err := windows.AssignProcessToJobObject(job, process.Process); err != nil {
		_ = windows.TerminateProcess(process.Process, 1)
		_, _ = fmt.Fprintf(os.Stderr, "assign browser to job: %v\n", err)
		return 1
	}
	if _, err := windows.ResumeThread(process.Thread); err != nil {
		_ = windows.TerminateProcess(process.Process, 1)
		_, _ = fmt.Fprintf(os.Stderr, "resume browser: %v\n", err)
		return 1
	}
	if _, err := windows.WaitForSingleObject(process.Process, windows.INFINITE); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "wait for browser: %v\n", err)
		return 1
	}
	_ = windows.TerminateJobObject(job, 0)
	var exitCode uint32
	if err := windows.GetExitCodeProcess(process.Process, &exitCode); err != nil {
		return 1
	}
	return int(exitCode)
}
