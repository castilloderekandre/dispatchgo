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

	table.Append("ID", fmt.Sprintf("%s", location.ID))
	table.Append("Name", fmt.Sprintf("%s", location.ClientID))
	table.Append("Name", fmt.Sprintf("%s", location.Name))
	table.Append("Address", fmt.Sprintf("%s", location.Address))
	table.Append("Created At", fmt.Sprintf("%s", location.CreatedAt.Time.Format(time.RFC3339)))
	table.Append("Deleted At", fmt.Sprintf("%s", location.DeletedAt.Time.Format(time.RFC3339)))

	if err := table.Render(); err != nil {
		fmt.Fprintln(os.Stderr, "render error:", err)
	}
}

func PrintClient(client *queries.Client) {
	table := newTable()
	table.Header("Field", "Value")

	table.Append("ID", fmt.Sprintf("%s", client.ID))
	table.Append("Name", fmt.Sprintf("%s", client.Name))
	table.Append("Created At", fmt.Sprintf("%s", client.CreatedAt.Time.Format(time.RFC3339)))
	table.Append("Deleted At", fmt.Sprintf("%s", client.DeletedAt.Time.Format(time.RFC3339)))

	if err := table.Render(); err != nil {
		fmt.Fprintln(os.Stderr, "render error:", err)
	}
}
