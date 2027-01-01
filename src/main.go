//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	service "github.com/topsinoty/topsi-journal/modules/bindings/journal"
	"github.com/topsinoty/topsi-journal/modules/bindings/process"
	"github.com/topsinoty/topsi-lib/go/wire"
)

const retention = 1024

type entry struct {
	origin   string
	tick     uint64
	category string
	detail   string
}

var entries []entry

func init() {
	service.Exports.Record = wire.Serve2(record)
}

func record(category service.ID, detail string) wire.Unit {
	origin, err := wire.Take(process.Origin())

	if err != nil {
		return wire.Done(err)
	}

	if len(entries) >= retention {
		entries = entries[1:]
	}

	entries = append(entries, entry{
		origin:   string(origin.Process),
		tick:     uint64(origin.Tick),
		category: string(category),
		detail:   detail,
	})

	return wire.Done(nil)
}

func main() {}
