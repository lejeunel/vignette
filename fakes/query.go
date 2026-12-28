package fake

import (
	im "github.com/lejeunel/vignette/entities/image"
	qu "github.com/lejeunel/vignette/modules/query"
	"go.tomakado.io/dumbql/schema"
)

type FilterValidator struct {
	Err error
	Got string
}

func (c *FilterValidator) Validate(q string) error {
	c.Got = q
	if c.Err != nil {
		return c.Err
	}
	return nil
}

type FilterStrParser struct {
	Err  error
	sql  string
	args []any
}

func (p FilterStrParser) ParseToSql(q string) (*qu.SQLizer, error) {
	if p.Err != nil {
		return nil, p.Err
	}
	sqlizer := qu.NewSQLizer(p.sql, p.args)
	return &sqlizer, nil
}

type OrderStrParser struct {
	Err  error
	Args im.OrderingArgs
}

func (o *OrderStrParser) Parse(q string) (im.OrderingArgs, error) {
	if o.Err != nil {
		return im.OrderingArgs{}, o.Err
	}
	return o.Args, nil
}

// MakeImageQueryParsers is a simplified counterpart of the sqlite adapter's
// MakeQueryParsers: filtering on "collection" only, ordering on "ingested_at" only.
func MakeImageQueryParsers() (qu.FilterParser, qu.OrderParser) {
	fb := qu.NewFilterParserBuilder()
	fb.AddField("collection", schema.Is[string](), qu.WithDescription("Name of collection"))
	ob := qu.NewOrderParserBuilder()
	ob.AddField("ingested_at", qu.WithDescription("Date/time of ingestion (ISO format)"))
	return fb.Build(), ob.Build()
}
