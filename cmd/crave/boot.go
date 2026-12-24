package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// اللوج: بيتفتح قبل أي سطر تاني في البرنامج، وبيتكتب على القرص فورًا،
// عشان لو البرنامج مات على طول يبقى فيه أثر بيقول وصل لفين.
var (
	bootLogPathStr string
	bootLogFile    *os.File
)

func logDirs() []string {
	var out []string
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		out = append(out, filepath.Join(la, "Crave"))
	}
	if d, err := os.UserConfigDir(); err == nil {
		out = append(out, filepath.Join(d, "Crave"))
	}
	if exe, err := os.Executable(); err == nil {
		out = append(out, filepath.Dir(exe))
	}
	out = append(out, os.TempDir())
	return out
}

func openBootLog() {
	for _, d := range logDirs() {
		if d == "" {
			continue
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			continue
		}
		p := filepath.Join(d, "log.txt")
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			continue
		}
		bootLogPathStr = p
		bootLogFile = f
		return
	}
}

// bootLogPath: مكان ملف اللوج، اللي بيتقال للمستخدم لو حصل حاجة.
func bootLogPath() string {
	return bootLogPathStr
}

func bootLog(format string, args ...any) {
	line := time.Now().Format("2006-01-02 15:04:05.000") + "  " + fmt.Sprintf(format, args...)
	if bootLogFile != nil {
		fmt.Fprintln(bootLogFile, line)
		bootLogFile.Sync()
		return
	}
	fmt.Println(line)
}

func init() {
	openBootLog()
	exe, _ := os.Executable()
	bootLog("======== start ========")
	bootLog("exe: %s", exe)
	bootLog("args: %v", os.Args)
	bootLog("os: %s %s %s", runtime.GOOS, runtime.GOARCH, runtime.Version())
	bootLog("pid: %d", os.Getpid())
	bootLog("screen: %s", screenInfo())
	bootLog("log: %s", bootLogPathStr)
}
