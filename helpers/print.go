package helpers

import (
	"fmt"
	"os"
	"time"

	"dispatch/queries"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func newTable() *tablewriter.Table {
	return tablewriter.NewTable(os.Stdout,
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Symbols: tw.NewSymbols(tw.StyleASCII), // +---+ style borders
		})),
		tablewriter.WithHeaderAlignment(tw.AlignLeft),
		tablewriter.WithRowAlignment(tw.AlignLeft),
	)
}

func PrintLocation(location *queries.Location) {
	table := newTable()
	table.Header("Field", "Value")

	table.Append("UUID", fmt.Sprintf("%s", location.Uuid))
	table.Append("Name", fmt.Sprintf("%s", location.Name))
	table.Append("Address", fmt.Sprintf("%s", location.Address))
	table.Append("Created At", fmt.Sprintf("%s", location.CreatedAt.Time.Format(time.RFC3339)))

	if err := table.Render(); err != nil {
		fmt.Fprintln(os.Stderr, "render error:", err)
	}
}
