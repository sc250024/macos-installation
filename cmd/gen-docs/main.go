// Package main generates Markdown documentation for the macos-install CLI.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sc250024/macos-installation/cmd/macos-install/cmd"
	"github.com/sc250024/macos-installation/internal/constants"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func main() {
	docsDir := "docs/macos-install"

	// First remove the docsDir entirely
	if err := os.RemoveAll(docsDir); err != nil {
		log.Fatal(fmt.Errorf("failed to remove docs directory: %w", err))
	}

	// Create docsDir
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		log.Fatal(fmt.Errorf("failed to create docs directory: %w", err))
	}

	// Get the root command
	rootCmd := cmd.GetRootCmd()

	// Generate markdown documentation tree with custom formatting
	fmt.Printf("🔧 Generating CLI documentation in '%s' directory...\n", docsDir)

	err := genMarkdownTreeCustom(rootCmd, docsDir)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to generate documentation: %w", err))
	}

	fmt.Printf("✅ Documentation generated successfully!\n")

	// List generated files with file sizes
	files, err := filepath.Glob(filepath.Join(docsDir, "*.md"))
	if err != nil {
		log.Printf("⚠️  Warning: could not list generated files: %v\n", err)

		return
	}

	fmt.Printf("\n📄 Generated %d documentation files:\n", len(files))

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			fmt.Printf("   • %s (error reading file info)\n", file)

			continue
		}

		fmt.Printf("   • %s (%d bytes)\n", file, info.Size())
	}

	// Create an index file
	indexPath := filepath.Join(docsDir, "README.md")
	fmt.Printf("\n📋 Creating index file: %s\n", indexPath)

	if err := createIndex(indexPath, files); err != nil {
		log.Printf("⚠️  Warning: could not create index file: %v\n", err)
	}

	fmt.Printf("\n🎉 Documentation generation completed at %s\n", time.Now().UTC().Format("2006-01-02T15:04:05Z07:00"))
}

// genMarkdownTreeCustom generates markdown documentation for all commands with custom formatting.
func genMarkdownTreeCustom(cmd *cobra.Command, dir string) error {
	for _, c := range cmd.Commands() {
		if !c.IsAvailableCommand() || c.IsAdditionalHelpTopicCommand() {
			continue
		}

		if err := genMarkdownTreeCustom(c, dir); err != nil {
			return err
		}
	}

	basename := strings.ReplaceAll(cmd.CommandPath(), " ", "_") + ".md"
	filename := filepath.Join(dir, basename)

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create documentation file %s: %w", filename, err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("⚠️  Warning: could not close file %s: %v\n", filename, err)
		}
	}(file)

	return genMarkdownCustom(cmd, file)
}

func wrapWriteErr(err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("write documentation: %w", err)
}

// writeUsageSection writes usage.
func writeUsageSection(cmd *cobra.Command, writer io.Writer) error {
	_, err := fmt.Fprintf(writer, "```\n%s\n", cmd.UseLine())
	if err != nil {
		return wrapWriteErr(err)
	}

	if len(cmd.Aliases) > 0 {
		for _, alias := range cmd.Aliases {
			aliasUseLine := strings.Replace(cmd.UseLine(), cmd.Name(), alias, 1)

			_, err = fmt.Fprintf(writer, "%s\n", aliasUseLine)
			if err != nil {
				return wrapWriteErr(err)
			}
		}
	}

	_, err = fmt.Fprintf(writer, "```\n\n")
	if err != nil {
		return wrapWriteErr(err)
	}

	return nil
}

// writeSubcommandsSection writes subcommands section (NEW FEATURE).
func writeSubcommandsSection(cmd *cobra.Command, writer io.Writer) error {
	_, err := fmt.Fprintf(writer, "### Available Commands\n\n")
	if err != nil {
		return wrapWriteErr(err)
	}

	children := cmd.Commands()
	sort.Sort(byName(children))

	for _, child := range children {
		if !child.IsAvailableCommand() || child.IsAdditionalHelpTopicCommand() {
			continue
		}

		cname := child.Name()
		link := strings.ReplaceAll(child.CommandPath(), " ", "_") + ".md"

		if len(child.Short) > 0 {
			_, err = fmt.Fprintf(writer, "* **[%s](%s)**: %s\n", cname, link, child.Short)
		} else {
			_, err = fmt.Fprintf(writer, "* **[%s](%s)**\n", cname, link)
		}

		if err != nil {
			return wrapWriteErr(err)
		}
	}

	_, err = fmt.Fprintf(writer, "\n")
	if err != nil {
		return wrapWriteErr(err)
	}

	return nil
}

// writeSeeAlsoSection writes See also section.
func writeSeeAlsoSection(cmd *cobra.Command, writer io.Writer) error {
	_, err := fmt.Fprintf(writer, "### See also\n\n")
	if err != nil {
		return wrapWriteErr(err)
	}

	if cmd.HasParent() {
		parent := cmd.Parent()
		pname := parent.CommandPath()
		link := strings.ReplaceAll(pname, " ", "_") + ".md"

		_, err = fmt.Fprintf(writer, "* [%s](%s)\t - %s\n", pname, link, parent.Short)
		if err != nil {
			return wrapWriteErr(err)
		}
	}

	children := cmd.Commands()
	sort.Sort(byName(children))

	for _, child := range children {
		if !child.IsAvailableCommand() || child.IsAdditionalHelpTopicCommand() {
			continue
		}

		cname := child.Name()
		link := strings.ReplaceAll(cmd.CommandPath(), " ", "_") + "_" + cname + ".md"

		_, err = fmt.Fprintf(writer, "* [%s %s](%s)\t - %s\n", cmd.CommandPath(), cname, link, child.Short)
		if err != nil {
			return wrapWriteErr(err)
		}
	}

	_, err = fmt.Fprintf(writer, "\n")
	if err != nil {
		return wrapWriteErr(err)
	}

	return nil
}

// genMarkdownCustom generates custom markdown documentation for a single command.
func genMarkdownCustom(cmd *cobra.Command, writer io.Writer) error {
	cmd.InitDefaultHelpCmd()
	cmd.InitDefaultHelpFlag()

	if _, err := fmt.Fprintf(writer, "## %s\n\n", cmd.CommandPath()); err != nil {
		return wrapWriteErr(err)
	}

	for _, section := range buildMarkdownSections(cmd, writer) {
		if err := section(); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(writer, "###### Auto generated by spf13/cobra on %s\n", time.Now().Format("2-Jan-2006"))

	return wrapWriteErr(err)
}

func buildMarkdownSections(cmd *cobra.Command, writer io.Writer) []func() error {
	writef := func(format string, args ...any) func() error {
		return func() error {
			_, err := fmt.Fprintf(writer, format, args...)

			return wrapWriteErr(err)
		}
	}

	var sections []func() error

	if len(cmd.Short) > 0 {
		sections = append(sections, writef("%s\n\n", cmd.Short))
	}

	if len(cmd.Aliases) > 0 {
		sections = append(sections,
			writef("**Aliases:** %s\n\n", strings.Join(cmd.Aliases, ", ")))
	}

	if len(cmd.Long) > 0 {
		sections = append(sections, writef("### Synopsis\n\n%s\n\n", strings.TrimSpace(cmd.Long)))
	}

	if cmd.Runnable() {
		sections = append(sections,
			func() error { return writeUsageSection(cmd, writer) })
	}

	if len(cmd.Example) > 0 {
		sections = append(sections,
			writef("### Examples\n\n```\n%s\n```\n\n", cmd.Example))
	}

	if cmd.HasAvailableSubCommands() {
		sections = append(sections,
			func() error { return writeSubcommandsSection(cmd, writer) })
	}

	sections = append(sections, buildFlagSections(cmd, writef)...)

	if hasSeeAlso(cmd) {
		sections = append(sections,
			func() error { return writeSeeAlsoSection(cmd, writer) })
	}

	return sections
}

// buildFlagSections lists the flags of the command itself apart from the ones it
// inherits, so that no flag is documented twice on one page.
func buildFlagSections(cmd *cobra.Command, writef func(string, ...any) func() error) []func() error {
	var sections []func() error

	if ownFlags := cmd.NonInheritedFlags(); ownFlags.HasAvailableFlags() {
		sections = append(sections,
			writef("### Options\n\n```\n%s```\n\n",
				sanitizeFlagUsage(ownFlags.FlagUsages())))
	}

	if cmd.HasAvailableInheritedFlags() {
		sections = append(sections,
			writef("### Options inherited from parent commands\n\n```\n%s```\n\n",
				sanitizeFlagUsage(cmd.InheritedFlags().FlagUsages())))
	}

	return sections
}

func hasSeeAlso(cmd *cobra.Command) bool {
	return cmd.HasParent() || cmd.HasAvailableSubCommands()
}

// sanitizeFlagUsage replaces the home directory of whoever generates the
// documentation with a generic one, so that the output is the same on every machine.
func sanitizeFlagUsage(usage string) string {
	return strings.ReplaceAll(usage, constants.UserHomeDir, "$HOME")
}

func createIndex(indexPath string, files []string) error {
	var content strings.Builder
	content.WriteString(`# macos-install CLI Documentation

This directory contains auto-generated documentation for the macos-install CLI tool.

## Available Commands

`)

	// Sort files and create index entries
	for _, file := range files {
		baseName := filepath.Base(file)
		if baseName == "README.md" {
			continue
		}

		// Convert filename to command name
		commandName := strings.TrimSuffix(baseName, ".md")
		commandName = strings.ReplaceAll(commandName, "_", " ")

		_, _ = fmt.Fprintf(&content, "- [%s](%s)\n", commandName, baseName)
	}

	_, _ = fmt.Fprintf(&content, `
## Generation Info

- Generated on: %s
- Generator: Cobra's GenMarkdownTree function
- CLI Version: See [version command](macos-install_version.md)

To regenerate this documentation, run:
`+"```bash\nmake docs\n```\n", time.Now().UTC().Format("2006-01-02T15:04:05Z07:00"))

	if err := os.WriteFile(indexPath, []byte(content.String()), 0644); err != nil {
		return fmt.Errorf("write documentation index %s: %w", indexPath, err)
	}

	return nil
}
