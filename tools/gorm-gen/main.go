//go:generate go run $GOFILE "../../internal/query"
package main

import (
	"financial-bi/pkg/model"
	"os"

	"gorm.io/gen"
)

func main() {
	path := "./internal/query"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	g := gen.NewGenerator(gen.Config{
		OutPath: path,
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
	})

	// Generate basic type-safe DAO API for struct
	g.ApplyBasic(
		model.Shop{},
		model.Product{},
		model.Invoice{},
		model.InvoiceItem{},
	)

	// Generate the code
	g.Execute()
}
