package fake

import (
	qu "github.com/lejeunel/vignette/modules/query"
	"go.tomakado.io/dumbql/schema"
)

func MakeFakeQueryParsers() (qu.FilterParser, qu.OrderParser) {
	fb := qu.NewFilterParserBuilder()
	fb.AddField("collection", schema.Is[string](), qu.WithDescription("Name of collection"))
	ob := qu.NewOrderParserBuilder()
	ob.AddField("ingested_at", qu.WithDescription("Date/time of ingestion (ISO format)"))
	return fb.Build(), ob.Build()
}
