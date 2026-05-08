// scbedit is a command-line wrapper around the scbedit library. It mirrors
// the read-only modes of the older Python tool (tools/scb_parse.py) and adds
// a roundtrip subcommand that exercises the byte-exact serializer.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/bill-rich/scbedit"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	sub := os.Args[1]
	args := os.Args[2:]
	switch sub {
	case "show":
		runShow(args)
	case "symbols":
		runSymbols(args)
	case "teams":
		runTeams(args)
	case "roundtrip":
		runRoundtrip(args)
	case "ban":
		runBan(args)
	case "help", "-h", "--help":
		usage(os.Stdout)
	default:
		fmt.Fprintf(os.Stderr, "scbedit: unknown subcommand %q\n", sub)
		usage(os.Stderr)
		os.Exit(2)
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `Usage: scbedit <subcommand> [args]

Subcommands:
  show <file>                       Dump chunk tree.
  symbols <file>                    Dump symbol table.
  teams <file> [--owner FACTION]    List ScriptTeams entries.
  roundtrip <file>                  Parse and re-serialize; report byte equality.
  ban <file> -o OUT --rule O:U ...  Patch teams matching OWNER:UNIT to maxInstances=0.`)
}

// splitPath pulls the first non-flag arg off the front so callers can write
// `scbedit <sub> <file> [flags...]` regardless of flag position.
func splitPath(args []string) (string, []string) {
	for i, a := range args {
		if !strings.HasPrefix(a, "-") {
			rest := append([]string{}, args[:i]...)
			rest = append(rest, args[i+1:]...)
			return a, rest
		}
	}
	return "", args
}

func mustLoad(path string) *scbedit.File {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: read %s: %v\n", path, err)
		os.Exit(1)
	}
	f, err := scbedit.Parse(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: parse %s: %v\n", path, err)
		os.Exit(1)
	}
	return f
}

func runSymbols(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: scbedit symbols <file>")
		os.Exit(2)
	}
	f := mustLoad(args[0])
	entries := f.Symbols.Entries()
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	for _, e := range entries {
		fmt.Printf("%5d  %s\n", e.ID, e.Name)
	}
}

func runShow(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: scbedit show <file>")
		os.Exit(2)
	}
	f := mustLoad(args[0])
	for _, c := range f.Chunks {
		printChunk(c, 0, f.Symbols)
	}
}

func runTeams(args []string) {
	fs := flag.NewFlagSet("teams", flag.ExitOnError)
	owner := fs.String("owner", "", "filter by teamOwner")
	path, rest := splitPath(args)
	_ = fs.Parse(rest)
	if path == "" || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: scbedit teams <file> [--owner FACTION]")
		os.Exit(2)
	}
	f := mustLoad(path)
	tb := f.Teams()
	if tb == nil {
		fmt.Fprintln(os.Stderr, "no ScriptTeams chunk found")
		os.Exit(1)
	}
	for _, d := range tb.Teams {
		o := d.GetString("teamOwner")
		if *owner != "" && o != *owner {
			continue
		}
		name := d.GetString("teamName")
		cond := d.GetString("teamProductionCondition")
		var units []string
		for i := 1; i <= 7; i++ {
			u := d.GetString(fmt.Sprintf("teamUnitType%d", i))
			if u == "" {
				continue
			}
			minC := d.GetInt(fmt.Sprintf("teamUnitMinCount%d", i))
			maxC := d.GetInt(fmt.Sprintf("teamUnitMaxCount%d", i))
			units = append(units, fmt.Sprintf("%s(%d-%d)", u, minC, maxC))
		}
		fmt.Printf("[%s] %s  cond=%q units=%s\n", o, name, cond, strings.Join(units, ","))
	}
}

func runRoundtrip(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: scbedit roundtrip <file>")
		os.Exit(2)
	}
	orig, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: read %s: %v\n", args[0], err)
		os.Exit(1)
	}
	f, err := scbedit.Parse(orig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: parse: %v\n", err)
		os.Exit(1)
	}
	out, err := f.Bytes()
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: serialize: %v\n", err)
		os.Exit(1)
	}
	if !bytes.Equal(orig, out) {
		fmt.Fprintf(os.Stderr, "MISMATCH: in=%d bytes out=%d bytes\n", len(orig), len(out))
		first := -1
		min := len(orig)
		if len(out) < min {
			min = len(out)
		}
		for i := 0; i < min; i++ {
			if orig[i] != out[i] {
				first = i
				break
			}
		}
		fmt.Fprintf(os.Stderr, "first differing offset: %#x\n", first)
		os.Exit(1)
	}
	fmt.Printf("OK: %d bytes round-trip identical\n", len(orig))
}

type rule struct {
	owner string
	unit  string
}

type ruleFlag struct{ rules *[]rule }

func (rf ruleFlag) String() string { return "" }
func (rf ruleFlag) Set(s string) error {
	idx := strings.Index(s, ":")
	if idx <= 0 || idx == len(s)-1 {
		return fmt.Errorf("rule %q: expected OWNER:UNIT", s)
	}
	*rf.rules = append(*rf.rules, rule{owner: s[:idx], unit: s[idx+1:]})
	return nil
}

func runBan(args []string) {
	fs := flag.NewFlagSet("ban", flag.ExitOnError)
	out := fs.String("o", "", "output path")
	dry := fs.Bool("dry-run", false, "report changes without writing")
	var rules []rule
	fs.Var(ruleFlag{&rules}, "rule", "OWNER:UNIT (repeatable; '*' for any owner)")
	path, rest := splitPath(args)
	_ = fs.Parse(rest)
	if path == "" || fs.NArg() != 0 || (!*dry && *out == "") || len(rules) == 0 {
		fmt.Fprintln(os.Stderr, "usage: scbedit ban <file> -o OUT --rule OWNER:UNIT [--rule ...] [--dry-run]")
		os.Exit(2)
	}
	f := mustLoad(path)
	tb := f.Teams()
	if tb == nil {
		fmt.Fprintln(os.Stderr, "no ScriptTeams chunk found")
		os.Exit(1)
	}
	modified := 0
	for _, r := range rules {
		hits := 0
		for _, d := range tb.Teams {
			o := d.GetString("teamOwner")
			if r.owner != "*" && o != r.owner {
				continue
			}
			matches := false
			for i := 1; i <= 7; i++ {
				if d.GetString(fmt.Sprintf("teamUnitType%d", i)) == r.unit {
					matches = true
					break
				}
			}
			if !matches {
				continue
			}
			if d.GetInt("teamMaxInstances") == 0 {
				continue
			}
			fmt.Printf("patch %q: maxInstances %d -> 0\n", d.GetString("teamName"), d.GetInt("teamMaxInstances"))
			d.SetInt("teamMaxInstances", 0)
			modified++
			hits++
		}
		fmt.Printf("rule %s:%s -> %d team(s)\n", r.owner, r.unit, hits)
	}
	if *dry {
		fmt.Printf("DRY RUN: would have modified %d team(s)\n", modified)
		return
	}
	data, err := f.Bytes()
	if err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: serialize: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "scbedit: write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d team(s) modified)\n", *out, modified)
}

// ----- pretty printer -----

func printChunk(c *scbedit.Chunk, depth int, syms *scbedit.SymbolTable) {
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%s%s v%d\n", indent, c.Label, c.Version)
	switch b := c.Body.(type) {
	case *scbedit.RawBody:
		fmt.Printf("%s  <opaque %d bytes>\n", indent, len(b.Data))
	case *scbedit.NestedBody:
		for _, child := range b.Children {
			printChunk(child, depth+1, syms)
		}
	case *scbedit.TeamsBody:
		for i, d := range b.Teams {
			name := d.GetString("teamName")
			fmt.Printf("%s  team[%d] %s\n", indent, i, name)
			for _, p := range d.Pairs {
				if p.Key == "teamName" {
					continue
				}
				fmt.Printf("%s    %s = %s\n", indent, p.Key, fmtPair(p))
			}
		}
	case *scbedit.ScriptsPlayersBody:
		for i, p := range b.Players {
			fmt.Printf("%s  player[%d] %q\n", indent, i, p.Name)
			if p.Dict != nil {
				for _, dp := range p.Dict.Pairs {
					fmt.Printf("%s    %s = %s\n", indent, dp.Key, fmtPair(dp))
				}
			}
		}
	case *scbedit.ScriptBody:
		flags := []string{}
		if b.Active {
			flags = append(flags, "active")
		}
		if b.OneShot {
			flags = append(flags, "one-shot")
		}
		diff := ""
		if b.Easy {
			diff += "E"
		}
		if b.Normal {
			diff += "N"
		}
		if b.Hard {
			diff += "H"
		}
		if diff != "" {
			flags = append(flags, "diff="+diff)
		}
		if b.Subroutine {
			flags = append(flags, "subroutine")
		}
		if c.Version >= 2 && b.DelaySeconds != 0 {
			flags = append(flags, fmt.Sprintf("delay=%ds", b.DelaySeconds))
		}
		fmt.Printf("%s  name=%q [%s]\n", indent, b.Name, strings.Join(flags, ","))
		for _, child := range b.Children {
			printChunk(child, depth+1, syms)
		}
	case *scbedit.ScriptGroupBody:
		flags := []string{}
		if b.Active {
			flags = append(flags, "active")
		} else {
			flags = append(flags, "inactive")
		}
		if c.Version >= 2 && b.Subroutine {
			flags = append(flags, "subroutine")
		}
		fmt.Printf("%s  group=%q [%s]\n", indent, b.Name, strings.Join(flags, ","))
		for _, child := range b.Children {
			printChunk(child, depth+1, syms)
		}
	case *scbedit.ConditionBody:
		name, _ := syms.NameOf(b.NameSymID)
		fmt.Printf("%s  cond %s (type=%d) [%s]\n", indent, name, b.Type, fmtParams(b.Params))
	case *scbedit.ScriptActionBody:
		name, _ := syms.NameOf(b.NameSymID)
		fmt.Printf("%s  %s %s (type=%d) [%s]\n", indent, strings.ToLower(c.Label), name, b.Type, fmtParams(b.Params))
	}
}

func fmtPair(p *scbedit.DictPair) string {
	switch p.Type {
	case scbedit.DictBool:
		return fmt.Sprintf("%v (bool)", p.BoolVal)
	case scbedit.DictInt:
		return fmt.Sprintf("%d (int)", p.IntVal)
	case scbedit.DictReal:
		return fmt.Sprintf("%g (real)", p.RealVal)
	case scbedit.DictAsciiString:
		return fmt.Sprintf("%q (string)", p.StrVal)
	case scbedit.DictUnicodeString:
		return fmt.Sprintf("%q (wstring)", p.WStrVal)
	}
	return "?"
}

func fmtParams(ps []scbedit.Parameter) string {
	parts := make([]string, len(ps))
	for i, p := range ps {
		if p.Type == scbedit.Coord3DParamType {
			parts[i] = fmt.Sprintf("(%g,%g,%g)", p.X, p.Y, p.Z)
			continue
		}
		var seg []string
		if p.String != "" {
			seg = append(seg, fmt.Sprintf("%q", p.String))
		}
		if p.Int != 0 {
			seg = append(seg, fmt.Sprintf("int=%d", p.Int))
		}
		if p.Real != 0 {
			seg = append(seg, fmt.Sprintf("real=%g", p.Real))
		}
		if len(seg) == 0 {
			seg = []string{"0"}
		}
		parts[i] = fmt.Sprintf("t%d:%s", p.Type, strings.Join(seg, " "))
	}
	return strings.Join(parts, ", ")
}
