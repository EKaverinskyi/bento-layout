package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/EKaverinskyi/bento-layout/internal/layout"
)

// rootEnvVar names the environment variable that holds the bento root.
const rootEnvVar = "BENTO_ROOT"

// envFlags holds the flags shared by env and env install.
type envFlags struct {
	layout, layoutsDir, root string
}

func (f *envFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.layout, "layout", "", "layout to use: a name in --layouts-dir or a path to a layout directory (required)")
	cmd.Flags().StringVar(&f.root, "bento-root", "", "bento root directory (default: $"+rootEnvVar+")")
	cmd.Flags().StringVar(&f.layoutsDir, "layouts-dir", "layouts", "directory searched for layouts given by name")
	_ = cmd.MarkFlagRequired("layout")
}

// rootOrEnv returns the --bento-root value, or else $BENTO_ROOT.
func (f *envFlags) rootOrEnv() (string, error) {
	root := f.root
	if root == "" {
		root = os.Getenv(rootEnvVar)
	}
	if root == "" {
		return "", fmt.Errorf("no bento root: pass --bento-root or set %s", rootEnvVar)
	}
	return root, nil
}

func newEnvCmd() *cobra.Command {
	var f envFlags
	cmd := &cobra.Command{
		Use:   "env --layout <layout> [--bento-root <dir>]",
		Short: "Print shell code that adds the layout's on_path folders to PATH (or manage it in .zshrc)",
		Long: `Print POSIX shell code (bash, zsh) that adds the folders the layout marks
on_path to PATH. Nothing is changed on disk. Use it from your shell startup file:

  eval "$(bento-layout env --layout personal --layouts-dir ~/path/to/layouts)"

or let "env install" write that for you, and "env uninstall" remove it again.

The bento root is --bento-root, or else the BENTO_ROOT environment variable. It
is an error if neither is set, or if it exists but is not a directory. If the
root does not exist (for example the drive is not mounted) nothing is printed
and the exit code is 0, even if the layout cannot be found, so a shell that
starts without the drive stays quiet. Folders that do not exist are skipped.
A folder already on PATH is not added again. The first on_path folder in the
layout comes first on PATH.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := f.rootOrEnv()
			if err != nil {
				return err
			}
			// Check the root before loading the layout, so that a shell started
			// without the drive stays quiet even if the layout is not found.
			if mounted, err := checkRoot(root); err != nil || !mounted {
				return err // not mounted: nothing to print
			}
			dir, err := resolveLayoutDir(f.layout, f.layoutsDir)
			if err != nil {
				return err
			}
			l, err := layout.Load(dir)
			if err != nil {
				return err
			}
			// Each folder is prepended, so emit them in reverse: the first
			// folder in the layout then comes first on PATH.
			dirs := layout.PathDirs(l, root)
			for i := len(dirs) - 1; i >= 0; i-- {
				q := shellQuote(dirs[i])
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "case \":$PATH:\" in *\":\"%s\":\"*) ;; *) export PATH=%s\"${PATH:+:$PATH}\" ;; esac\n", q, q); err != nil {
					return err
				}
			}
			return nil
		},
	}
	f.add(cmd)
	cmd.AddCommand(newEnvInstallCmd(), newEnvUninstallCmd())
	return cmd
}

func newEnvInstallCmd() *cobra.Command {
	var f envFlags
	var rcFile string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "install --layout <layout> [--bento-root <dir>] [--rc <file>] [--dry-run]",
		Short: "Add the PATH setup for the layout to your shell startup file",
		Long: `Write one line to a shell startup file: --rc, or else ~/.zshrc or ~/.bashrc
depending on $SHELL. The line exports BENTO_ROOT, set to --bento-root (or, if
that is not given, the current $BENTO_ROOT), and runs "bento-layout env" for the
layout, so new shells put the layout's on_path folders on PATH. The line is
preceded by a comment line starting with "# bento-layout:".

If that comment is already in the file, it and the line after it (if it is the
line this command wrote) are replaced; otherwise both are appended. So the file
has one such line however often you run install. The layout and root are checked
first; if anything is wrong, or the file has more than one such comment, the
file is not changed and the error says why. --dry-run shows the result without
writing. A symlinked file is edited through the link. Put --layout and the other flags
after "install": flags before it belong to the printing "env" command and are
not passed on, so the command stops with an error instead of writing a file.
A --bento-root that does not exist gives a warning but is still written, for a
drive that is not mounted now.

Remove it again with "env uninstall".`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runInstall(cmd, f, rcFile, dryRun)
		},
	}
	f.add(cmd)
	cmd.Flags().StringVar(&rcFile, "rc", "", "the startup file (default: ~/.zshrc or ~/.bashrc, from $SHELL)")
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show the result without writing")
	return cmd
}

func newEnvUninstallCmd() *cobra.Command {
	var rcFile string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "uninstall [--rc <file>] [--dry-run]",
		Short: "Remove the PATH setup written by \"env install\" from your shell startup file",
		Long: `Remove the comment and the line that "env install" wrote (and the blank line it
put before them), leaving the rest of the file as it was. The file is --rc, or
else ~/.zshrc or ~/.bashrc depending on $SHELL. If there is no such comment,
nothing is changed. A line after the comment that this command did not write
is kept. Errors leave the file unchanged. --dry-run shows what would happen
without writing.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return editRC(cmd, rcFile, dryRun, removeManagedLine, "")
		},
	}
	cmd.Flags().StringVar(&rcFile, "rc", "", "the startup file (default: ~/.zshrc or ~/.bashrc, from $SHELL)")
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show the result without writing")
	return cmd
}

// checkRoot reports whether root exists. A missing root is not an error (the
// drive may be unmounted); a root that is not a directory is.
func checkRoot(root string) (bool, error) {
	st, err := os.Stat(root)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	case err != nil:
		return false, err
	case !st.IsDir():
		return false, fmt.Errorf("%s is not a directory", root)
	}
	return true, nil
}

// shellQuote quotes s as one POSIX shell word using single quotes.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// installMarker starts the comment line that flags the managed line.
const installMarker = "# bento-layout:"

// managedPrefix starts the line that "env install" writes below the comment.
const managedPrefix = "export " + rootEnvVar + "="

// legacyPrefix starts the line written by earlier versions, which is also
// replaced.
const legacyPrefix = "command -v bento-layout "

// installComment is the full comment line written above the managed line.
const installComment = installMarker + ` PATH setup; "bento-layout env install" replaces the next line`

// runInstall writes the managed eval line to the startup file.
func runInstall(cmd *cobra.Command, f envFlags, rcFile string, dryRun bool) error {
	root, err := f.rootOrEnv()
	if err != nil {
		return err
	}
	mounted, err := checkRoot(root)
	if err != nil {
		return err
	}
	if !mounted {
		// Allowed, for a drive that is not mounted now, but likely a typo.
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s does not exist; writing the line anyway\n", root); err != nil {
			return err
		}
	}
	dir, err := resolveLayoutDir(f.layout, f.layoutsDir)
	if err != nil {
		return err
	}
	if _, err := layout.Load(dir); err != nil {
		return err
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	// One line: it sets BENTO_ROOT for the shell, then adds the PATH folders.
	line := managedPrefix + shellQuote(absRoot) + "; if command -v bento-layout >/dev/null 2>&1; then " +
		`eval "$(bento-layout env --layout ` + shellQuote(absDir) + `)"; else ` +
		"echo 'bento-layout: not found in PATH, so the bento PATH setup was skipped' >&2; fi"

	return editRC(cmd, rcFile, dryRun, func(old string) (string, string, error) {
		return applyManagedLine(old, installComment, line)
	}, installComment+"\n"+line+"\n")
}

// editRC reads the startup file (the default one if rcFile is empty), applies
// edit to its content and writes the result atomically. edit returns the new
// content and an action word; "unchanged" means nothing is written. preview is
// shown by --dry-run after the action. A missing file is never created by an
// edit that leaves it unchanged.
func editRC(cmd *cobra.Command, rcFile string, dryRun bool, edit func(string) (string, string, error), preview string) error {
	var err error
	if rcFile == "" {
		if rcFile, err = defaultRC(); err != nil {
			return err
		}
	}
	target, err := resolveRC(rcFile)
	if err != nil {
		return err
	}
	old, mode, err := readRC(target)
	if err != nil {
		return err
	}
	updated, action, err := edit(old)
	if err != nil {
		return fmt.Errorf("%s: %w", rcFile, err)
	}
	out := cmd.OutOrStdout()
	if action == "unchanged" {
		_, err = fmt.Fprintf(out, "%s: nothing to change\n", rcFile)
		return err
	}
	if dryRun {
		_, err = fmt.Fprintf(out, "%s: would be %s\n%s", rcFile, action, preview)
		return err
	}
	if err := writeFileAtomic(target, []byte(updated), mode); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s: %s\n", rcFile, action)
	return err
}

// defaultRC picks the startup file from $SHELL.
func defaultRC() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch filepath.Base(os.Getenv("SHELL")) {
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	}
	return "", errors.New("cannot tell the shell from $SHELL; pass --rc <file>")
}

// resolveRC follows symlinks (for example a dotfiles manager) so the real file
// is edited and the link is kept. A missing file is returned as is.
func resolveRC(p string) (string, error) {
	r, err := filepath.EvalSymlinks(p)
	switch {
	case err == nil:
		return r, nil
	case errors.Is(err, os.ErrNotExist):
		if _, lerr := os.Lstat(p); lerr == nil {
			return "", fmt.Errorf("%s is a broken symlink", p)
		}
		return p, nil
	}
	return "", err
}

// readRC returns the file's content and mode; a missing file reads as empty.
func readRC(p string) (string, os.FileMode, error) {
	st, err := os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", 0o644, nil
	}
	if err != nil {
		return "", 0, err
	}
	if !st.Mode().IsRegular() {
		return "", 0, fmt.Errorf("%s is not a regular file", p)
	}
	b, err := os.ReadFile(p)
	return string(b), st.Mode().Perm(), err
}

// writeFileAtomic writes data to a temporary file next to p, then renames it.
func writeFileAtomic(p string, data []byte, mode os.FileMode) (err error) {
	f, err := os.CreateTemp(filepath.Dir(p), ".bento-layout-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(mode)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), p)
}

// findManaged returns the index of the marker comment (-1 if absent) and the
// end (exclusive) of the managed span: the marker plus our line after it, if
// that line is ours. More than one marker is an error.
func findManaged(lines []string) (at, end int, err error) {
	at = -1
	for i, l := range lines {
		if strings.HasPrefix(l, installMarker) {
			if at >= 0 {
				return 0, 0, fmt.Errorf("more than one %q comment (lines %d and %d); remove the extra ones and run again", installMarker, at+1, i+1)
			}
			at = i
		}
	}
	if at < 0 {
		return -1, -1, nil
	}
	end = at + 1
	if end < len(lines) && (strings.HasPrefix(lines[end], managedPrefix) || strings.HasPrefix(lines[end], legacyPrefix)) {
		end++ // any other line after the marker is kept
	}
	return at, end, nil
}

// applyManagedLine returns content with comment+line in place: it replaces the
// existing marker comment and the line after it, or appends both. action is
// "added", "updated" or "unchanged". More than one marker is an error.
func applyManagedLine(content, comment, line string) (updated, action string, err error) {
	lines := strings.Split(content, "\n")
	at, end, err := findManaged(lines)
	if err != nil {
		return "", "", err
	}
	if at < 0 {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		if content != "" {
			content += "\n"
		}
		return content + comment + "\n" + line + "\n", "added", nil
	}
	repl := []string{comment, line}
	if slices.Equal(lines[at:end], repl) {
		return content, "unchanged", nil
	}
	out := append(append(append([]string{}, lines[:at]...), repl...), lines[end:]...)
	return withFinalNewline(strings.Join(out, "\n")), "updated", nil
}

// removeManagedLine returns content without the marker comment, our line after
// it, and the blank line that applyManagedLine puts before them. action is
// "removed", or "unchanged" if there is no marker.
func removeManagedLine(content string) (updated, action string, err error) {
	lines := strings.Split(content, "\n")
	at, end, err := findManaged(lines)
	if err != nil {
		return "", "", err
	}
	if at < 0 {
		return content, "unchanged", nil
	}
	if at > 0 && (lines[at-1] == "" || lines[at-1] == "\r") {
		at-- // the blank line install added (also in a CRLF file)
	}
	out := append(append([]string{}, lines[:at]...), lines[end:]...)
	return withFinalNewline(strings.Join(out, "\n")), "removed", nil
}

// withFinalNewline makes a non-empty file end with a newline, so text appended
// to it later (echo >> file) starts on a line of its own.
func withFinalNewline(s string) string {
	if s != "" && !strings.HasSuffix(s, "\n") {
		return s + "\n"
	}
	return s
}
