package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// layoutsDir holds the minimal layout used by all tests.
var layoutsDir = filepath.Join("..", "..", "testdata", "layouts")

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Execute(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersionCommand(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.HasPrefix(out, "bento-layout ") {
		t.Errorf("stdout = %q, want prefix %q", out, "bento-layout ")
	}
}

func TestVersionFlag(t *testing.T) {
	code, out, _ := run(t, "--version")
	if code != 0 || !strings.HasPrefix(out, "bento-layout ") {
		t.Errorf("code = %d, stdout = %q", code, out)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, _, errOut := run(t, "nope")
	if code == 0 {
		t.Fatal("exit code = 0, want non-zero")
	}
	if !strings.Contains(errOut, "unknown command") {
		t.Errorf("stderr = %q, want unknown command error", errOut)
	}
}

func TestInitByName(t *testing.T) {
	target := t.TempDir()
	code, out, errOut := run(t, "init", "mini", target, "--layouts-dir", layoutsDir)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "created 4, 0 already existed") {
		t.Errorf("stdout = %q", out)
	}
	if st, err := os.Stat(filepath.Join(target, "alpha", "inner")); err != nil || !st.IsDir() {
		t.Errorf("alpha/inner missing: %v", err)
	}
}

func TestInitDryRun(t *testing.T) {
	target := filepath.Join(t.TempDir(), "x")
	dir := filepath.Join(layoutsDir, "mini")
	code, out, _ := run(t, "init", dir, target, "-n")
	if code != 0 || !strings.Contains(out, "would create "+filepath.Join(target, "alpha")+"\n") {
		t.Fatalf("code = %d, stdout = %q", code, out)
	}
	if _, err := os.Stat(target); err == nil {
		t.Error("dry run created target")
	}
}

func TestInitUnknownLayout(t *testing.T) {
	code, _, errOut := run(t, "init", "nope", t.TempDir(), "--layouts-dir", t.TempDir())
	if code == 0 || !strings.Contains(errOut, "not found") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestInitDryRunPathsRelativeToCwd(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join(layoutsDir, "mini"))
	if err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()
	t.Chdir(cwd)
	code, out, _ := run(t, "init", dir, ".", "-n")
	if code != 0 || !strings.Contains(out, "would create alpha\n") ||
		!strings.Contains(out, "would create alpha"+string(filepath.Separator)+"inner\n") {
		t.Fatalf("target .: code = %d, stdout = %q", code, out)
	}
	code, out, _ = run(t, "init", dir, "sub/bento", "-n")
	want := "would create " + filepath.Join("sub", "bento", "alpha") + "\n"
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("target sub/bento: code = %d, stdout = %q, want %q", code, out, want)
	}
	code, out, _ = run(t, "init", dir, filepath.Join(cwd, "abs"), "-n")
	if code != 0 || !strings.Contains(out, "would create abs"+string(filepath.Separator)+"alpha\n") {
		t.Fatalf("absolute target: code = %d, stdout = %q", code, out)
	}
}

func TestInitRequiresTarget(t *testing.T) {
	code, _, errOut := run(t, "init", "mini", "--layouts-dir", layoutsDir)
	if code != 1 || !strings.Contains(errOut, "accepts 2 arg(s), received 1") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestInitEmptyTarget(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join(layoutsDir, "mini"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	code, _, errOut := run(t, "init", dir, "")
	if code == 0 || !strings.Contains(errOut, "target is empty") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
	if entries, _ := os.ReadDir("."); len(entries) != 0 {
		t.Errorf("created %d entries despite error", len(entries))
	}
}

func TestInitRepairsDamagedLayout(t *testing.T) {
	target := t.TempDir()
	if code, _, errOut := run(t, "init", "mini", target, "--layouts-dir", layoutsDir); code != 0 {
		t.Fatalf("first init: code = %d, stderr = %q", code, errOut)
	}
	// Damage the layout: remove one folder and put a file in another.
	if err := os.Remove(filepath.Join(target, "gamma")); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "alpha", "inner", "keep.txt")
	if err := os.WriteFile(keep, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := run(t, "init", "mini", target, "--layouts-dir", layoutsDir)
	if code != 0 {
		t.Fatalf("second init: code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "created "+filepath.Join(target, "gamma")+"\n") {
		t.Errorf("stdout = %q, want gamma reported as created", out)
	}
	for _, other := range []string{"alpha", "inner", "beta"} {
		if strings.Contains(out, "created "+filepath.Join(target, other)+"\n") {
			t.Errorf("stdout = %q, %s must not be recreated", out, other)
		}
	}
	if !strings.Contains(out, "created 1, 3 already existed") {
		t.Errorf("stdout = %q, want summary \"created 1, 3 already existed\"", out)
	}
	if st, err := os.Stat(filepath.Join(target, "gamma")); err != nil || !st.IsDir() {
		t.Errorf("gamma not restored: %v", err)
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "data" {
		t.Errorf("existing file touched: %q, %v", data, err)
	}
}

func TestCheckPasses(t *testing.T) {
	layouts := filepath.Join("..", "..", "layouts")
	drive := t.TempDir()
	if code, _, errOut := run(t, "init", "personal", drive, "--layouts-dir", layouts); code != 0 {
		t.Fatalf("init: %q", errOut)
	}
	code, out, errOut := run(t, "check", "--layout", "personal", "--path", drive, "--layouts-dir", layouts)
	if code != 0 {
		t.Fatalf("code = %d, stdout = %q, stderr = %q", code, out, errOut)
	}
	if !strings.Contains(out, "-- personal: 17 rules, 0 failing") {
		t.Errorf("stdout = %q", out)
	}
}

func TestCheckFailingLayoutExitsNonZero(t *testing.T) {
	// mini has top-level folders no scenario uses, so U08 fails.
	code, out, _ := run(t, "check", "--layout", "mini", "--path", t.TempDir(), "--layouts-dir", layoutsDir, "--rules", filepath.Join("..", "..", "layouts", "rules.toml"))
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.Contains(out, "FAIL  U08") || !strings.Contains(out, "no scenario uses top-level folder: beta") {
		t.Errorf("stdout = %q", out)
	}
}

func TestCheckMissingRules(t *testing.T) {
	code, _, errOut := run(t, "check", "--layout", "mini", "--path", t.TempDir(), "--layouts-dir", layoutsDir)
	if code != 1 || !strings.Contains(errOut, "rules.toml") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestCheckRequiresBothFlags(t *testing.T) {
	layouts := filepath.Join("..", "..", "layouts")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no flags", []string{"check", "--layouts-dir", layouts}, "required flag(s)"},
		{"no path", []string{"check", "--layout", "personal", "--layouts-dir", layouts}, `"path"`},
		{"no layout", []string{"check", "--path", t.TempDir(), "--layouts-dir", layouts}, `"layout"`},
		{"positional", []string{"check", "personal", "--layout", "personal", "--path", t.TempDir()}, "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := run(t, tt.args...)
			if code != 1 || !strings.Contains(errOut, tt.want) {
				t.Errorf("code = %d, stderr = %q, want containing %q", code, errOut, tt.want)
			}
		})
	}
}

func TestCheckPathMustExist(t *testing.T) {
	code, _, errOut := run(t, "check", "--layout", "personal", "--path", filepath.Join(t.TempDir(), "nope"),
		"--layouts-dir", filepath.Join("..", "..", "layouts"))
	if code != 1 || errOut == "" {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestCheckPathAgainstCreatedLayout(t *testing.T) {
	layouts := filepath.Join("..", "..", "layouts")
	drive := t.TempDir()
	if code, _, errOut := run(t, "init", "personal", drive, "--layouts-dir", layouts); code != 0 {
		t.Fatalf("init: %q", errOut)
	}
	code, out, errOut := run(t, "check", "--layout", "personal", "--path", drive, "--layouts-dir", layouts)
	if code != 0 || !strings.Contains(out, "matches the layout") {
		t.Fatalf("code = %d, stdout = %q, stderr = %q", code, out, errOut)
	}

	if err := os.Remove(filepath.Join(drive, "config", "secrets")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(drive, "stray"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, _ = run(t, "check", "--layout", "personal", "--path", drive, "--layouts-dir", layouts)
	if code != 1 || !strings.Contains(out, "MISSING   config/secrets") || !strings.Contains(out, "extra     stray") {
		t.Errorf("code = %d, stdout = %q", code, out)
	}
}

func TestEnvPrintsExistingOnPathFolders(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", root)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut)
	}
	want := "'" + filepath.Join(root, "beta") + "'"
	if !strings.Contains(out, "export PATH="+want+`"${PATH:+:$PATH}"`) || strings.Count(out, "\n") != 1 {
		t.Errorf("stdout = %q", out)
	}
}

func TestEnvUsesBentoRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BENTO_ROOT", root)
	code, out, _ := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir)
	if code != 0 || !strings.Contains(out, filepath.Join(root, "beta")) {
		t.Errorf("code = %d, stdout = %q", code, out)
	}
}

func TestEnvSkipsMissingFolderAndMissingRoot(t *testing.T) {
	root := t.TempDir() // beta does not exist
	for _, p := range []string{root, filepath.Join(root, "unmounted")} {
		code, out, errOut := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", p)
		if code != 0 || out != "" || errOut != "" {
			t.Errorf("%s: code = %d, stdout = %q, stderr = %q", p, code, out, errOut)
		}
	}
}

func TestEnvNeedsRoot(t *testing.T) {
	t.Setenv("BENTO_ROOT", "")
	code, _, errOut := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir)
	if code == 0 || !strings.Contains(errOut, "BENTO_ROOT") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestShellQuote(t *testing.T) {
	if got, want := shellQuote("a b'c"), `'a b'\''c'`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEnvQuietWhenRootMissingEvenIfLayoutMissing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "unmounted")
	code, out, errOut := run(t, "env", "--layout", "nope", "--layouts-dir", layoutsDir, "--bento-root", root)
	if code != 0 || out != "" || errOut != "" {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, out, errOut)
	}
}

func TestEnvRootIsFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", f)
	if code == 0 || !strings.Contains(errOut, "not a directory") {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestEnvKeepsLayoutOrderAndEmptyPath(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"programs/bin", "games/bin"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errOut := run(t, "env", "--layout", filepath.Join("..", "..", "layouts", "personal"), "--bento-root", root)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut)
	}
	// Run the output in a shell with an empty PATH; sh is found by absolute path.
	cmd := exec.Command("/bin/sh", "-c", out+`printf '%s' "$PATH"`)
	cmd.Env = []string{"PATH="}
	got, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	progs, games := filepath.Join(root, "programs/bin"), filepath.Join(root, "games/bin")
	i, j := strings.Index(string(got), progs), strings.Index(string(got), games)
	if i < 0 || j < 0 || i > j || strings.HasSuffix(string(got), ":") {
		t.Errorf("PATH = %q; want programs/bin before games/bin, no trailing colon", got)
	}
}

func installArgs(rc string, extra ...string) []string {
	return append([]string{"env", "install", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", "/some/root", "--rc", rc}, extra...)
}

func TestInstallIsIdempotentAndReplaces(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "rc")
	if err := os.WriteFile(rc, []byte("export A=1\nalias x=y"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if code, _, errOut := run(t, installArgs(rc)...); code != 0 {
			t.Fatalf("code = %d, stderr = %q", code, errOut)
		}
	}
	got, _ := os.ReadFile(rc)
	s := string(got)
	if strings.Count(s, installMarker) != 1 || strings.Count(s, "export BENTO_ROOT='/some/root'; ") != 1 || strings.Contains(s, "--bento-root") ||
		!strings.HasPrefix(s, "export A=1\nalias x=y\n\n# bento-layout:") {
		t.Fatalf("rc = %q", s)
	}
	if st, _ := os.Stat(rc); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", st.Mode().Perm())
	}
	// An older-format line is replaced too.
	if err := os.WriteFile(rc, []byte(installComment+"\n"+legacyPrefix+"old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, installArgs(rc)...); code != 0 {
		t.Fatal("install over legacy line failed")
	}
	if got, _ := os.ReadFile(rc); strings.Contains(string(got), "old") || strings.Count(string(got), installMarker) != 1 {
		t.Fatalf("rc = %q", got)
	}
	// A change (another root) replaces the line instead of appending.
	args := installArgs(rc)
	args[len(args)-3] = "/other/root"
	if code, out, _ := run(t, args...); code != 0 || !strings.Contains(out, "updated") {
		t.Fatalf("code = %d, out = %q", code, out)
	}
	got, _ = os.ReadFile(rc)
	if s := string(got); strings.Count(s, installMarker) != 1 || !strings.Contains(s, "/other/root") || strings.Contains(s, "/some/root") {
		t.Errorf("rc = %q", s)
	}
}

func TestInstallErrorsLeaveFileUntouched(t *testing.T) {
	dir := t.TempDir()
	rc := filepath.Join(dir, "rc")
	twice := "# bento-layout: a\nx\n# bento-layout: b\ny\n"
	if err := os.WriteFile(rc, []byte(twice), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"two markers":    installArgs(rc),
		"missing layout": {"env", "install", "--layout", "nope", "--layouts-dir", layoutsDir, "--bento-root", "/r", "--rc", rc},
	}
	for name, args := range cases {
		code, _, errOut := run(t, args...)
		got, _ := os.ReadFile(rc)
		if code == 0 || errOut == "" || string(got) != twice {
			t.Errorf("%s: code = %d, stderr = %q, rc = %q", name, code, errOut, got)
		}
	}
	// No root anywhere.
	t.Setenv("BENTO_ROOT", "")
	code, _, errOut := run(t, "env", "install", "--layout", "mini", "--layouts-dir", layoutsDir, "--rc", filepath.Join(dir, "new"))
	if _, err := os.Stat(filepath.Join(dir, "new")); code == 0 || !strings.Contains(errOut, "BENTO_ROOT") || err == nil {
		t.Errorf("code = %d, stderr = %q, err = %v", code, errOut, err)
	}
}

func TestInstallDryRunAndSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real"), filepath.Join(dir, "link")
	if err := os.WriteFile(target, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run(t, installArgs(link, "--dry-run")...); code != 0 || !strings.Contains(out, "would be added") {
		t.Fatalf("code = %d, out = %q", code, out)
	}
	if b, _ := os.ReadFile(target); len(b) != 0 {
		t.Fatalf("dry run wrote %q", b)
	}
	if code, _, _ := run(t, installArgs(link)...); code != 0 {
		t.Fatal("install failed")
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Errorf("symlink replaced: %v", err)
	}
	if b, _ := os.ReadFile(target); !strings.Contains(string(b), installMarker) {
		t.Errorf("real file = %q", b)
	}
}

func TestApplyManagedLineEdgeCases(t *testing.T) {
	c, l := "# bento-layout: c", managedPrefix+"new"
	cases := []struct{ in, want, action string }{
		{"", c + "\n" + l + "\n", "added"},
		{c + "\n" + managedPrefix + "old\nrest\n", c + "\n" + l + "\nrest\n", "updated"},
		{c + "\n", c + "\n" + l + "\n", "updated"},
		{c + "\nexport FOO=1\n", c + "\n" + l + "\nexport FOO=1\n", "updated"}, // unrelated line is kept
		{"a\n" + c + "\n" + managedPrefix + "old\nb\n", "a\n" + c + "\n" + l + "\nb\n", "updated"},
		{"a\n" + c + "\n" + l + "\n", "a\n" + c + "\n" + l + "\n", "unchanged"},
	}
	for _, tc := range cases {
		got, action, err := applyManagedLine(tc.in, c, l)
		if err != nil || got != tc.want || action != tc.action {
			t.Errorf("%q: got %q, %s, %v; want %q, %s", tc.in, got, action, err, tc.want, tc.action)
		}
	}
}

func TestInstallRootIsFile(t *testing.T) {
	dir := t.TempDir()
	f, rc := filepath.Join(dir, "file"), filepath.Join(dir, "rc")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, "env", "install", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", f, "--rc", rc)
	if _, err := os.Stat(rc); code == 0 || !strings.Contains(errOut, "not a directory") || err == nil {
		t.Errorf("code = %d, stderr = %q, err = %v", code, errOut, err)
	}
}

func TestUninstallRestoresFile(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "rc")
	orig := "export A=1\nalias x=y\n"
	if err := os.WriteFile(rc, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, e := run(t, installArgs(rc)...); code != 0 {
		t.Fatal(e)
	}
	if code, out, _ := run(t, "env", "uninstall", "--rc", rc, "--dry-run"); code != 0 || !strings.Contains(out, "would be removed") {
		t.Fatalf("dry run: code = %d, out = %q", code, out)
	}
	if got, _ := os.ReadFile(rc); !strings.Contains(string(got), installMarker) {
		t.Fatal("dry run changed the file")
	}
	for i := 0; i < 2; i++ { // the second run changes nothing
		if code, _, e := run(t, "env", "uninstall", "--rc", rc); code != 0 {
			t.Fatal(e)
		}
	}
	if got, _ := os.ReadFile(rc); string(got) != orig {
		t.Errorf("rc = %q, want %q", got, orig)
	}
}

func TestUninstallEdgeCases(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "none")
	if code, out, _ := run(t, "env", "uninstall", "--rc", missing); code != 0 || !strings.Contains(out, "nothing to change") {
		t.Errorf("missing file: code = %d, out = %q", code, out)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("uninstall created the file")
	}
	two := filepath.Join(dir, "two")
	body := "# bento-layout: a\n# bento-layout: b\n"
	if err := os.WriteFile(two, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, "env", "uninstall", "--rc", two)
	if got, _ := os.ReadFile(two); code == 0 || errOut == "" || string(got) != body {
		t.Errorf("two markers: code = %d, stderr = %q, rc = %q", code, errOut, got)
	}
	if code, _, e := run(t, "env", "install", "--uninstall", "--rc", two); code == 0 || e == "" {
		t.Error("--install with --uninstall should fail")
	}
	if code, _, e := run(t, "env", "install", "--rc", two); code == 0 || !strings.Contains(e, "layout") {
		t.Errorf("env without --layout: code = %d, stderr = %q", code, e)
	}
}

func TestRemoveManagedLine(t *testing.T) {
	c := "# bento-layout: c"
	cases := []struct{ in, want string }{
		{"a\n\n" + c + "\n" + managedPrefix + "x\nb\n", "a\nb\n"},
		{c + "\n" + managedPrefix + "x\n", ""},
		{c + "\nexport FOO=1\n", "export FOO=1\n"}, // unrelated line kept
		{"a\n", "a\n"},
	}
	for _, tc := range cases {
		if got, _, err := removeManagedLine(tc.in); err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestInstalledLineWarnsWhenBinaryMissing(t *testing.T) {
	dir := t.TempDir()
	root, rc := filepath.Join(dir, "root"), filepath.Join(dir, "rc")
	if err := os.MkdirAll(filepath.Join(root, "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, e := run(t, "env", "install", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", root, "--rc", rc); code != 0 {
		t.Fatal(e)
	}
	cmd := exec.Command("/bin/sh", "-c", ". "+rc+`; printf 'ROOT=%s' "$BENTO_ROOT"`)
	cmd.Env = []string{"PATH=/usr/bin:/bin"} // no bento-layout here
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "bento-layout: not found in PATH") || string(out) != "ROOT="+root {
		t.Errorf("stderr = %q, stdout = %q", stderr.String(), out)
	}
}

func TestInstallKeepsFinalNewline(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "rc")
	if err := os.WriteFile(rc, []byte("a\n# bento-layout: old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, e := run(t, installArgs(rc)...); code != 0 {
		t.Fatal(e)
	}
	if got, _ := os.ReadFile(rc); !strings.HasSuffix(string(got), "\n") || strings.Count(string(got), installMarker) != 1 {
		t.Errorf("rc = %q", got)
	}
}

func TestInstallWarnsOnMissingRoot(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "rc")
	missing := filepath.Join(t.TempDir(), "typo")
	code, _, errOut := run(t, "env", "install", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", missing, "--rc", rc)
	got, _ := os.ReadFile(rc)
	if code != 0 || !strings.Contains(errOut, "warning: "+missing+" does not exist") || !strings.Contains(string(got), missing) {
		t.Errorf("code = %d, stderr = %q, rc = %q", code, errOut, got)
	}
}

func TestParentFlagsBeforeInstallDoNotRunIt(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "rc")
	code, _, errOut := run(t, "env", "--layout", "mini", "--layouts-dir", layoutsDir, "--bento-root", "/r", "install", "--rc", rc)
	if _, err := os.Stat(rc); code == 0 || errOut == "" || err == nil {
		t.Errorf("code = %d, stderr = %q, err = %v", code, errOut, err)
	}
}

func TestRemoveManagedLineCRLF(t *testing.T) {
	c := "# bento-layout: c"
	in := "a\r\n\r\n" + c + "\r\n" + managedPrefix + "x\r\nz\r\n"
	// The marker line and our line keep no "\r" check here: findManaged only
	// needs the line to start with the prefixes; the blank "\r" line goes too.
	got, _, err := removeManagedLine(in)
	if err != nil || got != "a\r\nz\r\n" {
		t.Errorf("got %q, %v", got, err)
	}
}
