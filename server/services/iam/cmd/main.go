package main

import (
	"github.com/ipuppet/aqua/server/pkg/infra/bootstrap"
	"github.com/ipuppet/aqua/server/services/iam"
)

func main() {
	bootstrap.Run(bootstrap.Service{
		Name:    iam.ServiceName,
		Factory: iam.Assemble,
	})
}
