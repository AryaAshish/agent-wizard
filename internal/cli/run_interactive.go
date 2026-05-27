package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func runWizard(stdout io.Writer, stdin io.Reader) error {
	return runWizardInteractive(stdout, stdin, true)
}

func runWizardInteractive(stdout io.Writer, stdin io.Reader, requireTTY bool) error {
	if requireTTY && !isInteractiveTerminal() {
		fmt.Fprintln(stdout, "wizard requires an interactive terminal (TTY). Example: agent-wizard add pr-review --source community")
		return nil
	}
	rd := bufio.NewReader(stdin)
	for {
		fmt.Fprintln(stdout, "")
		fmt.Fprintln(stdout, "1) Install a community skill")
		fmt.Fprintln(stdout, "2) Add team repo (Git)")
		fmt.Fprintln(stdout, "3) Exit")
		fmt.Fprint(stdout, "Choose [1-3]: ")
		line, err := rd.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		lineLower := strings.ToLower(line)
		if lineLower == "" || lineLower == "q" || lineLower == "3" {
			return nil
		}
		switch lineLower {
		case "1":
			if wizardInstallLoop(stdout, stdin, rd) {
				return nil
			}
		case "2":
			wizardAddTeamRepo(stdout, rd)
		default:
			fmt.Fprintln(stdout, "Enter 1, 2, 3, q, or empty to exit.")
		}
	}
}

// wizardInstallLoop returns true if user chose quit from picker.
func wizardInstallLoop(stdout io.Writer, stdin io.Reader, rd *bufio.Reader) (quitWizard bool) {
	for {
		ids, err := wizardCommunitySkillIDs()
		if err != nil {
			fmt.Fprintf(stdout, "error listing skills: %v\n", err)
			fmt.Fprint(stdout, "Press Enter to continue... ")
			_, _ = rd.ReadString('\n')
			return false
		}
		skill, act, err := pickCommunitySkill(stdout, stdin, rd, ids)
		if err != nil {
			fmt.Fprintf(stdout, "error: %v\n", err)
			fmt.Fprint(stdout, "Press Enter to continue... ")
			_, _ = rd.ReadString('\n')
			return false
		}
		switch act {
		case pickQuit:
			return true
		case pickMainMenu:
			return false
		case pickSelected:
			if err := runAdd([]string{skill, "--source", "community"}, stdout); err != nil {
				fmt.Fprintf(stdout, "error: %v\n", err)
				fmt.Fprintln(stdout, "hint: agent-wizard list --source-name community")
				fmt.Fprint(stdout, "Press Enter to continue... ")
				_, _ = rd.ReadString('\n')
				continue
			}
		}
	}
}

func wizardAddTeamRepo(stdout io.Writer, rd *bufio.Reader) {
	fmt.Fprint(stdout, "Source name (e.g. my-team): ")
	line, err := rd.ReadString('\n')
	if err != nil {
		return
	}
	name := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
	if name == "" {
		fmt.Fprintln(stdout, "name required")
		return
	}
	fmt.Fprint(stdout, "Git URL: ")
	line, err = rd.ReadString('\n')
	if err != nil {
		return
	}
	url := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
	if url == "" {
		fmt.Fprintln(stdout, "URL required")
		return
	}
	if err := runSources([]string{"add", "--name", name, "--kind", "git", "--git-url", url}, stdout); err != nil {
		fmt.Fprintf(stdout, "error: %v\n", err)
		fmt.Fprint(stdout, "Press Enter to continue... ")
		_, _ = rd.ReadString('\n')
	}
}
