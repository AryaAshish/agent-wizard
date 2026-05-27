package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/aryaashish/agent-wizard/internal/community"
	"github.com/aryaashish/agent-wizard/internal/config"
	"github.com/aryaashish/agent-wizard/internal/engine"
	"github.com/aryaashish/agent-wizard/internal/skills"
)

type pickAction int

const (
	pickSelected pickAction = iota
	pickMainMenu
	pickQuit
)

func wizardCommunitySkillIDs() ([]string, error) {
	cfgPath, err := config.DefaultPath()
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	srcCfg, ok := engine.ResolveSource(cfg, community.SourceName)
	if !ok {
		return nil, fmt.Errorf("community source not configured")
	}
	root, _, err := engine.MaterializeSource(srcCfg)
	if err != nil {
		return nil, err
	}
	found, err := skills.NewLocalPathSource(root).Discover()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(found))
	for _, s := range found {
		ids = append(ids, s.ID)
	}
	sort.Strings(ids)
	return ids, nil
}

// pickCommunitySkill lists bundled community skills; arrows + Enter on TTY, else numbered lines.
// rd must be the same bufio.Reader used by the wizard loop so stdin is not double-buffered.
func pickCommunitySkill(stdout io.Writer, stdin io.Reader, rd *bufio.Reader, ids []string) (skill string, action pickAction, err error) {
	if len(ids) == 0 {
		return "", pickMainMenu, fmt.Errorf("no community skills discovered")
	}
	f, ok := stdin.(*os.File)
	if ok && term.IsTerminal(int(f.Fd())) {
		old, e := term.MakeRaw(int(f.Fd()))
		if e == nil {
			defer func() { _ = term.Restore(int(f.Fd()), old) }()
			return pickCommunitySkillArrows(stdout, f, ids)
		}
	}
	return pickCommunitySkillLine(stdout, rd, ids)
}

func pickCommunitySkillLine(stdout io.Writer, rd *bufio.Reader, ids []string) (string, pickAction, error) {
	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "Community skills (number or id · Enter alone = pr-review if listed · 0/m menu · q quit)")
	for i, id := range ids {
		fmt.Fprintf(stdout, "  %3d  %s\n", i+1, id)
	}
	fmt.Fprint(stdout, "\nPick: ")
	line, err := rd.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			return "", pickQuit, nil
		}
		return "", pickSelected, err
	}
	line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
	switch strings.ToLower(line) {
	case "q", "quit":
		return "", pickQuit, nil
	case "m", "menu", "0":
		return "", pickMainMenu, nil
	case "":
		for _, id := range ids {
			if id == "pr-review" {
				return id, pickSelected, nil
			}
		}
		return ids[0], pickSelected, nil
	}
	if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(ids) {
		return ids[n-1], pickSelected, nil
	}
	for _, id := range ids {
		if id == line {
			return id, pickSelected, nil
		}
	}
	for _, id := range ids {
		if strings.Contains(strings.ToLower(id), strings.ToLower(line)) {
			return id, pickSelected, nil
		}
	}
	fmt.Fprintf(stdout, "unknown choice %q — try a number or exact id\n", line)
	return "", pickMainMenu, nil
}

func readArrowOrKey(stdin *os.File) (enter, up, down bool, ch byte, err error) {
	buf := make([]byte, 1)
	if _, err := stdin.Read(buf); err != nil {
		return false, false, false, 0, err
	}
	b := buf[0]
	switch b {
	case '\r', '\n':
		return true, false, false, b, nil
	case 'q', 'Q':
		return false, false, false, b, nil
	case 'm', 'M':
		return false, false, false, b, nil
	case 3:
		return false, false, false, b, nil
	case '\x1b':
		if _, err := stdin.Read(buf); err != nil {
			return false, false, false, 0, err
		}
		if buf[0] != '[' {
			return false, false, false, '\x1b', nil
		}
		seq := make([]byte, 0, 8)
		for {
			if _, err := stdin.Read(buf); err != nil {
				return false, false, false, 0, err
			}
			seq = append(seq, buf[0])
			c := buf[0]
			if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '~' {
				break
			}
			if len(seq) > 16 {
				break
			}
		}
		if len(seq) >= 1 {
			switch seq[0] {
			case 'A':
				return false, true, false, 0, nil
			case 'B':
				return false, false, true, 0, nil
			}
		}
		return false, false, false, '?', nil
	default:
		return false, false, false, b, nil
	}
}

func pickCommunitySkillArrows(stdout io.Writer, stdin *os.File, ids []string) (string, pickAction, error) {
	sel := 0
	for i, id := range ids {
		if id == "pr-review" {
			sel = i
			break
		}
	}
	header := "Community skills — ↑↓ · Enter install · m menu · q quit"

	printBlock := func() int {
		n := 0
		fmt.Fprintf(stdout, "%s\n", header)
		n++
		for i, id := range ids {
			prefix := "    "
			if i == sel {
				prefix = " ▸ "
			}
			fmt.Fprintf(stdout, "%s%s\n", prefix, id)
			n++
		}
		fmt.Fprintln(stdout)
		n++
		return n
	}

	lines := printBlock()

	for {
		enter, up, down, ch, err := readArrowOrKey(stdin)
		if err != nil {
			if err == io.EOF {
				return "", pickQuit, nil
			}
			return "", pickSelected, err
		}
		switch {
		case enter:
			return ids[sel], pickSelected, nil
		case up:
			if sel > 0 {
				sel--
			}
		case down:
			if sel < len(ids)-1 {
				sel++
			}
		case ch == 'q' || ch == 'Q' || ch == 3:
			return "", pickQuit, nil
		case ch == 'm' || ch == 'M':
			return "", pickMainMenu, nil
		default:
			continue
		}
		fmt.Fprintf(stdout, "\033[%dA", lines)
		fmt.Fprintf(stdout, "\033[J")
		lines = printBlock()
	}
}
