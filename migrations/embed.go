package migrations

import "embed"

// ClickHouseFS embeds ClickHouse SQL migration scripts into the binary.
//
//go:embed clickhouse/*.sql
var ClickHouseFS embed.FS
