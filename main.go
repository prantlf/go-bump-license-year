package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	pcre "github.com/GRbit/go-pcre/v2"
	"github.com/prantlf/go-cargs"
	"github.com/prantlf/go-cli"
	"github.com/prantlf/go-debug"
	"github.com/prantlf/go-osutil"
)

const version = "1.0.0"

const usage = `Bumps the last year in the license text in LICENSE and README.md files.

Usage: bump-license-year [options]

Options:
  -m|--message <message>  commit message
  -n|--name <name>        owner of the license (default is git user.name)
  -y|--year <year>        the last year (default is the current one)
  -d|--dry-run            print the changes on the console only
  -v|--verbose            print the changes on the console too
  -V|--version            print the version of the executable and exits
  -h|--help               print the usage information and exits

The default commit message: "docs: Bump license year".

Examples:
  $ bump-license-year
  $ bump-license-year -n "Ferdinand Prantl" -dv`

const defaultMessage = "docs: Bump license year"

type Opts struct {
	Message string
	Name    string
	Year    string
	Verbose bool
	DryRun  bool
}

var (
	errNoMatch   = errors.New("no match")
	errNoReplace = errors.New("no replace")
)

var d = debug.NewDebug("bump-license-year")

func main() {
	cli.Run(&cli.Cli{
		Input: cargs.Input{Version: version},
		Usage: usage,
	}, body)
}

func body(opts *Opts, _ []string) error {
	if opts.Message == "" {
		opts.Message = defaultMessage
	}
	name := opts.Name
	if name == "" {
		var err error
		if name, err = getName(); err != nil {
			return err
		}
	}
	year := opts.Year
	if year == "" {
		year = getYear()
	}
	twoYearRe, err := pcre.Compile(` (\d+)-(\d+) `+name+`$`, 0)
	if err != nil {
		return err
	}
	defer twoYearRe.Free()
	oneYearRe, err := pcre.Compile(` (\d+) `+name, 0)
	if err != nil {
		return err
	}
	defer oneYearRe.Free()
	replaced := false
	for _, fileName := range []string{"LICENSE", "README.md"} {
		changed, err := bumpLicenseYear(fileName, name, year, &twoYearRe, &oneYearRe, opts)
		if err != nil {
			return err
		}
		if changed {
			replaced = true
		}
	}
	if replaced {
		output, err := osutil.Execute(`git commit -am "` + opts.Message + `"`)
		if err != nil {
			return err
		}
		fmt.Println(output)
		if opts.Verbose {
			commit, err := osutil.Execute("git show")
			if err != nil {
				return err
			}
			fmt.Println(commit)
		}
	}
	return nil
}

func getName() (string, error) {
	name, err := osutil.Execute("git config user.name")
	if err != nil {
		return "", err
	}
	d.Log(`git user.name: "%s"`, name)
	return name, nil
}

func getYear() string {
	year := strconv.Itoa(time.Now().Year())
	d.Log(`current year: "%s"`, year)
	return year
}

// replace mimics the replace method from prantlf.pcre2: it returns errNoMatch
// if the pattern does not match and errNoReplace if the replacement does not
// change the subject.
func replace(re *pcre.Regexp, subject, template string) (string, error) {
	if !re.MatchStringWFlags(subject, 0) {
		return "", errNoMatch
	}
	result, err := re.ReplaceAllTemplateString(subject, template, 0)
	if err != nil {
		return "", err
	}
	if result == subject {
		return "", errNoReplace
	}
	return result, nil
}

func readLines(fileName string) ([]string, error) {
	content, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSuffix(string(content), "\n")
	if text == "" {
		return []string{}, nil
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines, nil
}

func bumpLicenseYear(fileName, name, year string, twoYearRe, oneYearRe *pcre.Regexp, opts *Opts) (bool, error) {
	dfileName := d.Rwd(fileName)
	d.Log(`reading "%s"`, dfileName)
	lines, err := readLines(fileName)
	if err != nil {
		return false, err
	}
	d.Log("received %d lines", len(lines))
	dryRun := ""
	if opts.DryRun {
		dryRun = " (dry run)"
	}
	template := ` $1-` + year + ` ` + name
	newLines := make([]string, 0, len(lines)+1)
	different := false
	replaced := false
	for _, line := range lines {
		if replaced {
			newLines = append(newLines, line)
			continue
		}
		newLine, err := replace(twoYearRe, line, template)
		if errors.Is(err, errNoMatch) {
			newLine, err = replace(oneYearRe, line, template)
		}
		switch {
		case err == nil:
			d.Log(`replacing "%s" with "%s"`, line, newLine)
			fmt.Printf("Replacing %s%s: %s\n", fileName, dryRun, newLine)
			newLines = append(newLines, newLine)
			different = line != newLine
			replaced = true
		case errors.Is(err, errNoMatch):
			newLines = append(newLines, line)
		case errors.Is(err, errNoReplace):
			d.Log(`no need to replace "%s"`, line)
			fmt.Printf("Retaining %s%s: %s\n", fileName, dryRun, line)
			newLines = append(newLines, line)
			different = false
			replaced = true
		default:
			return false, err
		}
	}
	if replaced {
		if different && !opts.DryRun {
			d.Log(`writing "%s"`, dfileName)
			newLines = append(newLines, "")
			if err := os.WriteFile(fileName, []byte(strings.Join(newLines, "\n")), 0o644); err != nil {
				return false, err
			}
			return true, nil
		}
	} else {
		fmt.Printf("No license line found in \"%s\".\n", fileName)
	}
	return false, nil
}
