package model

import "github.com/kubev2v/migration-planner/pkg/inventory"

type Result struct {
	Errors    []string
	Warnings  []string
	Inventory *inventory.Inventory
}
