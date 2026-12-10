package app

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

const usageHeader = `Usage:
    rdutil <command> [arguments]

Commands:
`

const usageFooter = `
Use "rdutil <command> -h" for command-specific help.
`

type commandUsage struct {
	name string
	desc string
}

var commandUsageList = []commandUsage{
	{
		name: "version",
		desc: "Show version",
	},
	{
		name: "usage",
		desc: "Show usage",
	},
	{
		name: "unpack",
		desc: "Unpack an .rdzip file to a directory",
	},
	{
		name: "pack",
		desc: "Pack a level directory to an .rdzip file",
	},
	{
		name: "syringe",
		desc: "Generate syringe icon",
	},
	{
		name: "preview",
		desc: "Generate preview image",
	},
}

func Usage() {
	usages := slices.Clone(commandUsageList)
	slices.SortStableFunc(usages, func(a, b commandUsage) int {
		return cmp.Compare(a.name, b.name)
	})

	maxCmdLen := 0

	for _, c := range usages {
		maxCmdLen = max(maxCmdLen, len(c.name))
	}

	var sb strings.Builder
	sb.WriteString(usageHeader)
	for _, c := range usages {
		sb.WriteString("    ")
		sb.WriteString(c.name)
		for range maxCmdLen - len(c.name) {
			sb.WriteByte(' ')
		}
		sb.WriteString("    ")
		sb.WriteString(c.desc)
		sb.WriteByte('\n')
	}
	sb.WriteString(usageFooter)

	fmt.Fprint(os.Stderr, sb.String())
}
