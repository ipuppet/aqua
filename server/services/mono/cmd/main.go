package main

import (
	"github.com/ipuppet/aqua/server/pkg/infra/bootstrap"
	"github.com/ipuppet/aqua/server/services/admin"
	"github.com/ipuppet/aqua/server/services/blog"
	"github.com/ipuppet/aqua/server/services/iam"
)

// main is the transitional deployment host: every bounded-context service runs
// in one process while independent service binaries remain the target topology.
func main() {
	bootstrap.RunAll([]bootstrap.Service{
		{Name: admin.ServiceName, Factory: admin.Assemble},
		{Name: iam.ServiceName, Factory: iam.Assemble},
		{Name: blog.ServiceName, Factory: blog.Assemble},
	})
}
